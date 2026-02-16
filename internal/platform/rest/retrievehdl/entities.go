package retrievehdl

type Request struct {
	Option string `json:"option" example:"Option1"`
	Speech string `json:"speech" example:"Speech1"`
}

type Response struct {
	Response string `json:"response" example:"The speech contains 7 words"`
}

type ErrorResponse struct {
	ErrorCode   string `json:"errorCode" example:"1234"`
	Description string `json:"description" example:"Detailed error message"`
}
