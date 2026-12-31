// Package config ...
package config

import (
	_ "embed"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"gopkg.in/yaml.v3"
)

// configDefaultYaml holds the embedded contents of config_defaults.yaml, used as
// the source of default values when no user config file exists yet.
//
//go:embed config_defaults.yaml
var configDefaultYaml []byte

const (
	// configFilename is the name of the config file stored in the user config directory.
	configFilename = "config.yaml"
	// osUserConfigGameDir is the name of the application's subdirectory within the OS user config directory.
	osUserConfigGameDir = "goplease"
)

// manager abstracts platform-specific loading and saving of the raw config bytes.
type manager interface {
	// load returns the raw config bytes, e.g. read from the user config directory.
	load() (data []byte, err error)
	// save persists the given raw config bytes.
	save(data []byte) error
}

// Config holds the application's runtime configuration, combining values
// loaded from YAML with values derived at load time (e.g. window dimensions).
type Config struct {
	Resolution string `yaml:"resolution"`
	Fullscreen bool   `yaml:"fullscreen"`

	// Window width & height will be parsed from resolution
	WindowW int `yaml:"-"`
	WindowH int `yaml:"-"`

	// Window is the window as the player last left it; nil until they
	// resize it, and then the game opens at that size, not Resolution.
	Window *Window `yaml:"window,omitempty"`

	GameServer struct {
		Addr   string `yaml:"addr"`
		Secure bool   `yaml:"secure"`
	} `yaml:"game_server"`

	ContentServer struct {
		Addr   string `yaml:"addr"`
		Secure bool   `yaml:"secure"`
	} `yaml:"content_server"`

	// SoundVolume is the volume of music and effects, scaled by the general volume.
	SoundVolume SoundVolume `yaml:"sound_volume"`

	// Volume is the single volume that configs saved before SoundVolume hold,
	// which normalizeConfig moves into SoundVolume.
	Volume float64 `yaml:"volume,omitempty"`

	ShowGameLog       bool `yaml:"show_game_log"`
	AutoShowInfoPanel bool `yaml:"auto_show_info_panel"`

	// AutoBattle is whether a bot plays the battles of an adventure for the player, as they
	// last left it.
	AutoBattle bool `yaml:"auto_battle,omitempty"`

	// UpdateDismissed is the newest version the player said Later to: the
	// game does not ask about it again, only shows it in the main menu footer.
	UpdateDismissed string `yaml:"update_dismissed,omitempty"`

	// SkipTutorial disables tutorial overlays for new practice/scenario games.
	SkipTutorial bool `yaml:"skip_tutorial"`

	// TutorialsCompleted stores the IDs of completed tutorial chapters, the
	// briefings of the challenges won included.
	TutorialsCompleted []string `yaml:"tutorials_completed"`

	// ActiveMatch is the online match the player is in, kept so they can
	// get back into it after the connection drops or the game is closed;
	// nil when not in one. See SetActiveMatch.
	ActiveMatch *ActiveMatch `yaml:"active_match,omitempty"`

	Keybindings *Keybindings `yaml:"keybindings"`

	DevMode struct {
		Enabled     bool `yaml:"enabled"`
		MockClient  bool `yaml:"mock_client"`
		LogProtocol bool `yaml:"log_protocol"`
	} `yaml:"dev_mode"`
}

// SoundVolume holds the volumes of the kinds of sound, each in [0, 1]. The
// general volume scales both of the others.
type SoundVolume struct {
	General float64 `yaml:"general"`
	Music   float64 `yaml:"music"`
	Effects float64 `yaml:"effects"`
}

// Window is the size of the game window the player chose. Width and Height
// are its size when not maximized, kept while it is.
type Window struct {
	Width     int  `yaml:"width"`
	Height    int  `yaml:"height"`
	Maximized bool `yaml:"maximized,omitempty"`
}

// minWindowSide is the smallest width or height of a saved window that is
// used; a smaller one is taken for a broken config.
const minWindowSide = 200

// StartWindowSize is the size the game window opens at: the one the player
// left it at, or else the one Resolution gives.
func (c *Config) StartWindowSize() (width, height int) {
	if w := c.Window; w != nil && w.Width >= minWindowSide && w.Height >= minWindowSide {
		return w.Width, w.Height
	}

	return c.WindowW, c.WindowH
}

// ActiveMatch identifies an online match the player can rejoin.
type ActiveMatch struct {
	ArenaID string `yaml:"arena_id"`
	// Token is the secret key the game server gave for rejoining.
	Token string `yaml:"token"`
}

// SetActiveMatch remembers the online match the player is in and saves the
// config, so the match can be rejoined even after the game is closed.
func SetActiveMatch(arenaID, token string) error {
	Get().ActiveMatch = &ActiveMatch{ArenaID: arenaID, Token: token}
	return Save()
}

// SetAutoBattle remembers whether a bot plays the battles for the player and saves the
// config, for the next battle to begin so.
func SetAutoBattle(on bool) error {
	Get().AutoBattle = on
	return Save()
}

// ClearActiveMatch forgets the active match once it is over.
func ClearActiveMatch() error {
	if Get().ActiveMatch == nil {
		return nil
	}
	Get().ActiveMatch = nil
	return Save()
}

// Keybindings defines keyboard shortcuts for game actions.
type Keybindings struct {
	Move            *ebiten.Key `yaml:"move,omitempty"`
	Ability1        *ebiten.Key `yaml:"ability_1,omitempty"`
	Ability2        *ebiten.Key `yaml:"ability_2,omitempty"`
	Ability3        *ebiten.Key `yaml:"ability_3,omitempty"`
	Ability4        *ebiten.Key `yaml:"ability_4,omitempty"`
	Ability5        *ebiten.Key `yaml:"ability_5,omitempty"`
	Ability6        *ebiten.Key `yaml:"ability_6,omitempty"`
	ShowGameLog     *ebiten.Key `yaml:"show_game_log,omitempty"`
	ShowCoordinates *ebiten.Key `yaml:"show_coordinates,omitempty"`
	EndTurn         *ebiten.Key `yaml:"end_turn,omitempty"`

	// Those of an adventure.
	AutoBattle    *ebiten.Key `yaml:"auto_battle,omitempty"`
	UseChalk      *ebiten.Key `yaml:"use_chalk,omitempty"`
	ToggleMinimap *ebiten.Key `yaml:"toggle_minimap,omitempty"`
}

// Clash reports whether the actions bound at a and b, fields of k, cannot share a key: both
// are of use in a battle, or both in the dungeon between battles. Auto battle is of use in both.
func (k *Keybindings) Clash(a, b **ebiten.Key) bool {
	inDungeon := func(ref **ebiten.Key) bool { return ref == &k.UseChalk || ref == &k.ToggleMinimap }

	return a == &k.AutoBattle || b == &k.AutoBattle || inDungeon(a) == inDungeon(b)
}

// addNew gives the actions that came later than others their keys of def, for a config saved
// before they had any. A key the player has put on another action stays there.
func (k *Keybindings) addNew(def *Keybindings) {
	// The fifth ability's key was that of auto battle before there was a fifth: that moves on.
	if k.Ability5 == nil && k.Ability6 == nil && same(k.AutoBattle, def.Ability5) &&
		def.AutoBattle != nil && !k.taken(&k.AutoBattle, *def.AutoBattle) {
		k.AutoBattle = nil
	}
	for _, b := range []struct{ key, def **ebiten.Key }{
		{&k.Ability5, &def.Ability5},
		{&k.Ability6, &def.Ability6},
		{&k.AutoBattle, &def.AutoBattle},
		{&k.UseChalk, &def.UseChalk},
		{&k.ToggleMinimap, &def.ToggleMinimap},
	} {
		if *b.key == nil && *b.def != nil && !k.taken(b.key, **b.def) {
			*b.key = *b.def
		}
	}
}

// same reports whether a and b are one key.
func same(a, b *ebiten.Key) bool { return a != nil && b != nil && *a == *b }

// taken reports whether key already does something where the action bound at ref is of use.
func (k *Keybindings) taken(ref **ebiten.Key, key ebiten.Key) bool {
	return slices.ContainsFunc([]**ebiten.Key{
		&k.Move, &k.Ability1, &k.Ability2, &k.Ability3, &k.Ability4, &k.Ability5, &k.Ability6,
		&k.ShowGameLog, &k.ShowCoordinates, &k.EndTurn, &k.AutoBattle, &k.UseChalk, &k.ToggleMinimap,
	}, func(used **ebiten.Key) bool { return *used != nil && **used == key && k.Clash(ref, used) })
}

// loadConfigOnce ensures the config is loaded and parsed only once.
var loadConfigOnce sync.Once
var loadDefaultConfigOnce sync.Once

// loadedConfig caches the config loaded by Get; nil until the first call.
var loadedConfig *Config
var loadedDefaultConfig *Config

// confM is the platform-specific manager used to load and save the config.
// It is nil until the first call to Get, which initializes it via newConfigManager.
var confM manager

// Get returns the application config, loading and parsing it from the user
// config directory (falling back to config_defaults.yaml) on the first call
// and returning the cached value on subsequent calls. It panics if loading,
// unmarshaling, or resolution parsing fails.
func Get() *Config {
	loadConfigOnce.Do(func() {
		var err error

		confM = newConfigManager()
		data, err := confM.load()
		if err != nil {
			panic(err)
		}

		conf := new(Config)
		err = yaml.Unmarshal(data, conf)
		if err != nil {
			panic(err)
		}

		normalizeConfig(conf)

		loadedConfig = conf
	})

	return loadedConfig
}

// Save marshals the current config to YAML and persists it via the
// platform-specific manager. It calls Get to obtain the config, which also
// guarantees the manager has been initialized.
func Save() error {
	data, err := yaml.Marshal(Get())
	if err != nil {
		return fmt.Errorf("save config: marshal: %w", err)
	}

	return confM.save(data)
}

func defaultConfig() *Config {
	loadDefaultConfigOnce.Do(func() {
		conf := new(Config)
		err := yaml.Unmarshal(configDefaultYaml, conf)
		if err != nil {
			panic(err)
		}
		loadedDefaultConfig = conf
	})

	return loadedDefaultConfig
}

func normalizeConfig(conf *Config) {
	defConf := defaultConfig()

	if conf.Keybindings == nil {
		conf.Keybindings = defConf.Keybindings
	}
	conf.Keybindings.addNew(defConf.Keybindings)

	w, h, err := parseResolution(conf.Resolution)
	if err != nil {
		panic(err)
	}

	conf.WindowW = w
	conf.WindowH = h

	conf.GameServer = defConf.GameServer
	conf.ContentServer = defConf.ContentServer

	if conf.Volume > 0 && conf.SoundVolume == (SoundVolume{}) {
		conf.SoundVolume = SoundVolume{General: conf.Volume, Music: conf.Volume, Effects: conf.Volume}
	}
	conf.Volume = 0

	conf.TutorialsCompleted = migrateTutorials(conf.TutorialsCompleted)
}

// legacyTutorialIDs maps the names tutorial chapters were saved under before
// they had IDs to those IDs. Chapters added since are never saved by name,
// so the list does not grow.
var legacyTutorialIDs = map[string]string{
	"Get to know the Basics":  "basics",
	"Ambush!":                 "ambush",
	"Arrow to the Knee":       "arrow_to_the_knee",
	"Ashes to Ashes":          "ashes_to_ashes",
	"Back in a Blink":         "back_in_a_blink",
	"Boxed In":                "boxed_in",
	"Cornered":                "cornered",
	"Eye of the Storm":        "eye_of_the_storm",
	"Hang In There":           "hang_in_there",
	"Knives in the Dark":      "knives_in_the_dark",
	"A Rock and a Hard Place": "rock_and_a_hard_place",
}

// migrateTutorials returns the completed chapters with those saved by name
// turned into IDs, each listed once, so players keep their progress.
func migrateTutorials(completed []string) []string {
	ids := make([]string, 0, len(completed))
	for _, id := range completed {
		if newID, ok := legacyTutorialIDs[id]; ok {
			id = newID
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}

	return ids
}

// parseResolution parses a resolution string in "WIDTHxHEIGHT" format (e.g.
// "800x600") and returns the corresponding width and height.
func parseResolution(res string) (width, height int, err error) {
	_, err = fmt.Sscanf(res, "%dx%d", &width, &height)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid resolution format: %w (expecting '800x600', got '%s')", err, res)
	}
	return width, height, nil
}

// IsWASM reports whether the binary is running in a WebAssembly (GOARCH=wasm) build.
func IsWASM() bool {
	return runtime.GOARCH == "wasm"
}

// isOldFormat detects a config saved before the server_addr format change.
// It used to be a full URL with scheme and path (e.g. "ws://localhost:8090/play/"),
// now it's just "host:port" (e.g. "localhost:8090"), with the scheme
// (ws/wss, http/https) determined separately by the Secure field.
// The presence of "://" is a reliable marker of the old format.
func isOldFormat(addr string) bool {
	return strings.Contains(addr, "://")
}
