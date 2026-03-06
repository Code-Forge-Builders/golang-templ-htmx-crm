package user

const (
	SortDirAsc  = "asc"
	SortDirDesc = "desc"
)

type CreateUserDto struct {
	Name     string `json:"name" validate:"required,min=3,max=255"`
	Login    string `json:"login" validate:"required,min=3,max=255,unique"`
	Password string `json:"password" validate:"required,min=8,max=255"`
}

type FilterUserDto struct {
	Page        int    `json:"page" validate:"required,min=1"`
	PageSize    int    `json:"page_size" validate:"default=10"`
	SearchField string `json:"search_field" validate:"omitempty"`
	SearchValue string `json:"search_value" validate:"omitempty"`
	SortField   string `json:"sort_field" validate:"omitempty"`
	SortDir     string `json:"sort_dir" validate:"omitempty"`
}

type UserListDto struct {
	Users    []User `json:"users"`
	Total    int    `json:"total"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
}
