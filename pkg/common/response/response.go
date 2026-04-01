package response

type Response[T any] struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data T           `json:"data"`
}

func SuccessMsg[T any](data T) *Response[T] {
	return &Response[T]{
		Code: 0,
		Msg:  "SUCCESS",
		Data: data,
	}
}

func FailMsg(msg string) *Response[any] {
	return &Response[any]{
		Code: -1,
		Msg:  msg,
	}
}