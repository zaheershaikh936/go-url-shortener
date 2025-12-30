package validation

type Create_short_url struct {
	Url string `validate:"required"` 
}

type Get_short_url struct {
	Url string `validate:"required"`
}