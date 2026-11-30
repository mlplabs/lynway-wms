package dto

type CreateContainerRequest struct {
	Name string `json:"name,omitempty" example:"Коробка #1"`
}

type CreateContainerResponse struct {
	ID       int    `json:"id" example:"42"`
	Name     string `json:"name" example:"Коробка #1"`
	Type     int    `json:"type" example:"0"`
	ParentID int    `json:"parent_id" example:"0"`
	RootID   int    `json:"root_id" example:"42"`
	Depth    int    `json:"depth" example:"0"`
	QRCode   string `json:"qr_code" example:"wms://cnt/42"`
}
