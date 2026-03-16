package xphttpbridgego

type HealthCheckResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

type GetAllRefsParams struct {
	FetchSize int `url:"fetch_size"`
}

type RefInfo struct {
	RefName          string `json:"ref_name"`
	RefType          string `json:"ref_type"`
	Writeable        bool   `json:"writeable"`
	ValueType        string `json:"value_type"`
	ValueDescription string `json:"value_description"`
}

type GetAllRefsResponse struct {
	Status  int       `json:"status"`
	Message string    `json:"message"`
	Refs    []RefInfo `json:"refs"`
}

type GetRefValueParams struct {
	RefName string `url:"ref_name"`
}

type GetRefValueResponse struct {
	Status   int    `json:"status"`
	Message  string `json:"message"`
	RefName  string `json:"ref_name"`
	RefValue any    `json:"ref_value"`
}

type SetRefValueParams struct {
	RefName string `url:"ref_name"`
}

type SetRefValueBody struct {
	RefValue any `json:"ref_value"`
}

type SetRefValueResponse struct {
	Status   int    `json:"status"`
	Message  string `json:"message"`
	RefName  string `json:"ref_name"`
	RefValue any    `json:"ref_value"`
}

type GetRefValuesParams struct {
	RefName string `url:"ref_name"`
}

type GetRefValuesResponse struct {
	Status    int    `json:"status"`
	Message   string `json:"message"`
	RefName   string `json:"ref_name"`
	RefValues []any  `json:"ref_values"`
}

type SetRefValuesParams struct {
	RefName string `url:"ref_name"`
}

type SetRefValuesBody struct {
	RefValues []any `json:"ref_values"`
}

type SetRefValuesResponse struct {
	Status    int    `json:"status"`
	Message   string `json:"message"`
	RefName   string `json:"ref_name"`
	RefValues []any  `json:"ref_values"`
}
