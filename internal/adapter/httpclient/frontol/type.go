package frontol

import "github.com/guregu/null/v5"

type Cmd struct {
	Params Params
}

type Params struct {
	Status                null.Int    `json:"@status,omitempty"`
	IDOrder               null.Int    `json:"@id_order,omitempty"`
	CashID                null.Int    `json:"@CashID,omitempty"`
	Number                null.Int    `json:"@number,omitempty"`
	PickUp                null.Int16  `json:"@PickUp,omitempty"`
	PlaceQnt              null.Int    `json:"@PlaceQnt,omitempty"`
	PickerID              null.Int    `json:"@picker_id,omitempty"`
	DocNum                null.Int    `json:"@DocNum,omitempty"`
	DeviceID              null.String `json:"@device_id,omitempty"`
	IDAssemblySheetHeader null.Int    `json:"@id_assemblysheet_header,omitempty"`
	GetType               null.Int    `json:"@get_type,omitempty"`
	AppVersion            null.String `json:"@app_version,omitempty"`
}
