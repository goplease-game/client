package contentclient

// DeviceAuthRequestStatus is the state of a device authorization flow.
type DeviceAuthRequestStatus string

// Device authorization states reported by the content server.
const (
	DeviceAuthRequestStatusPending  DeviceAuthRequestStatus = "pending"
	DeviceAuthRequestStatusApproved DeviceAuthRequestStatus = "approved"
	DeviceAuthRequestStatusDenied   DeviceAuthRequestStatus = "denied"
	DeviceAuthRequestStatusExpired  DeviceAuthRequestStatus = "expired"
	DeviceAuthRequestStatusConsumed DeviceAuthRequestStatus = "consumed"
)
