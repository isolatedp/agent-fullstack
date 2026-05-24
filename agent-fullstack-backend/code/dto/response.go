package dto

type InternalResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func NewInternalResponse(status bool, message string, data interface{}) InternalResponse {
	return InternalResponse{
		Status:  status,
		Message: message,
		Data:    data,
	}
}

type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func ToApiResponse(resp InternalResponse, overrideStatus ...int) ApiResponse {
	status := 0
	if resp.Status {
		status = 1
	}

	if len(overrideStatus) > 0 {
		status = overrideStatus[0]
	}

	return ApiResponse{
		Status:  status,
		Message: resp.Message,
		Data:    resp.Data,
	}
}
