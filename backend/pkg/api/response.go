package api

type Response struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func OK(data interface{}) Response {
	return Response{
		Code:    "OK",
		Message: "success",
		Data:    data,
	}
}

func Fail(code, message string) Response {
	return Response{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}
