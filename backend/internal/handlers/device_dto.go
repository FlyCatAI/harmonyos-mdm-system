package handlers

type CreateDeviceRequest struct {
	DeviceSN     string `json:"device_sn" binding:"required"`
	DeviceModel  string `json:"device_model" binding:"required"`
	OSVersion    string `json:"os_version"`
	Manufacturer string `json:"manufacturer" binding:"required"`
	IMEI         string `json:"imei"`
	MacAddress   string `json:"mac_address"`
}

type UpdateDeviceRequest struct {
	DeviceModel  string  `json:"device_model"`
	OSVersion    string  `json:"os_version"`
	Manufacturer string  `json:"manufacturer"`
	IMEI         string  `json:"imei"`
	MacAddress   string  `json:"mac_address"`
	GroupID      *string `json:"group_id"`
}
