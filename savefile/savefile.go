// Package savefile keeps the saved adventure, and the history of those over, on the player's
// device: in files, or in the browser's local storage. There is one of each at most.
package savefile

import "fmt"

// Load returns the save; nil if there is none.
func Load() ([]byte, error) {
	data, err := load(adventure)
	if err != nil {
		return nil, fmt.Errorf("load adventure: %w", err)
	}

	return data, nil
}

// Store keeps data as the save, in place of the one before.
func Store(data []byte) error {
	err := store(adventure, data)
	if err != nil {
		return fmt.Errorf("save adventure: %w", err)
	}

	return nil
}

// Remove removes the save, if there is one.
func Remove() error {
	err := remove(adventure)
	if err != nil {
		return fmt.Errorf("remove adventure: %w", err)
	}

	return nil
}

// LoadHistory returns the history; nil if there is none.
func LoadHistory() ([]byte, error) {
	data, err := load(history)
	if err != nil {
		return nil, fmt.Errorf("load history: %w", err)
	}

	return data, nil
}

// StoreHistory keeps data as the history, in place of what there was.
func StoreHistory(data []byte) error {
	err := store(history, data)
	if err != nil {
		return fmt.Errorf("save history: %w", err)
	}

	return nil
}
