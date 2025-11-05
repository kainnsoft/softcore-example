package mobileservice

import (
	"time"

	"github.com/guregu/null/v5"
)

type CalculateRequest struct {
	IDOrder               int64                 `json:"id_order"`
	NeedToPay             int64                 `json:"need_to_pay"`
	ShopNo                int64                 `json:"shopno"`
	PickerID              int64                 `json:"picker_id"`
	DeviceID              string                `json:"device_id"`
	AppVersion            string                `json:"app_version"`
	IDAssemblySheetHeader int64                 `json:"id_assembly_sheet_header"`
	OrderLines            []CalculateOrderLines `json:"order_lines,omitempty"`
	TovDM                 []CalculateTovDM      `json:"tov_dm,omitempty"`
	LinesDiff             []CalculateLinesDiff  `json:"lines_diff,omitempty"`
	Packages              []CalculatePackages   `json:"packages,omitempty"`
	RepeatPay             null.Bool             `json:"repeat_pay,omitempty"`
	PartnerAssembly       *int                  `json:"partner_assembly,omitempty"`
	ExtSettings           int64                 `json:"ext_settings"`
}

type CalculateOrderLines struct {
	IDTov           int64      `json:"id_tov"`
	Barcode         *string    `json:"barcode,omitempty"`
	IDKontr         *int       `json:"id_kontr,omitempty"`
	DateManufacture *time.Time `json:"date_manufacture,omitempty"`
	Quantity        float64    `json:"quantity"`
	GreenPrice      *float64   `json:"green_price,omitempty"`
	Warehouse       *int       `json:"warehouse,omitempty"`
}

type CalculateTovDM struct {
	IDTov             int64       `json:"id_tov"`
	Barcode           null.String `json:"barcode,omitempty"`
	GreenPrice        null.Int    `json:"greenprice,omitempty"`
	MarkingDataMatrix null.String `json:"markingDataMatrix,omitempty"`
}

type CalculateLinesDiff struct {
	IDTov     int64      `json:"id_tov"`
	Quantity  float64    `json:"quantity"`
	Collected null.Float `json:"collected,omitempty"`
	Reason    null.Int   `json:"reason,omitempty"`
}

type CalculatePackages struct {
	IDPackage   string   `json:"id_package"`
	IDGroupCell null.Int `json:"id_group_cell,omitempty"`
}

type CalculateResponse struct {
	Status  string                `json:"status"`
	Message string                `json:"message"`
	Data    calculateResponseData `json:"data,omitempty"`
}

type calculateResponseData struct {
	Result  int                 `json:"result,omitempty"`
	Message string              `json:"message,omitempty"`
	Errors  map[string][]string `json:"property_name,omitempty"`
}
