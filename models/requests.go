package models

// Floors
type FloorQuery struct {
	Id string `query:"id,required"`
}

// Buildings
type BuildingQuery struct {
	Id string `query:"id,required"`
}

// Graph Points
type PointsQuery struct {
	BuildingId *string `query:"buildingId"`
	FloorId    *string `query:"floorId"`
	Type       *string `query:"type"`
	Name       *string `query:"name"`
	Length     *int    `query:"length"`
}

type PointIdQuery struct {
	Id string `query:"id,required"`
}

type PathQuery struct {
	From string `query:"from,required"`
	To   string `query:"to,required"`
}

// Media
type MediaDeleteBody struct {
	Filename string `json:"filename"`
}

type MediaUploadBody struct {
	Filename string `json:"filename"`
	// SVG file bytes. JSON is a base64 string, which is how Go encodes []byte.
	Image []byte `json:"image" swaggertype:"string" format:"byte" example:"PHN2Zy8+"`
}

// Points Find
type SearchQuery struct {
	Name       string  `query:"name,required"`
	Length     *int    `query:"length"`
	Offset     *int    `query:"offset"`
	Type       *string `query:"type"`
	BuildingId *string `query:"buildingId"`
	FloorId    *string `query:"floorId"`
}

// Auth
type LoginRequest struct {
	Login    string `json:"login" validate:"required"`
	Password string `json:"password" validate:"required" format:"password"`
}

// Admin Users
type CreateUserRequest struct {
	DisplayableName string   `json:"displayableName"`
	Login           string   `json:"login" validate:"required"`
	Password        string   `json:"password" validate:"required" format:"password"`
	Role            UserRole `json:"role"`
}

type UpdateUserRequest struct {
	DisplayableName *string `json:"displayableName,omitempty"`
	Login           *string `json:"login,omitempty"`
	// Omitted or empty leaves the stored password unchanged.
	Password *string   `json:"password,omitempty" format:"password"`
	Role     *UserRole `json:"role,omitempty"`
}
