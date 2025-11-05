package domain

type AssemblyPrepareCommand struct {
	GeneralData        GeneralData
	HonestTrademark    []HonestTrademark
	OrderLines         []OrderLine
	CollectedLinesDiff []CollectedLinesDiff
	Packages           []Package
}

// HonestTrademark - ЧЗ.
type HonestTrademark struct {
	ProductID         string
	Barcode           string
	IsGreenPrice      bool
	MarkingDataMatrix string
}

type Package struct {
	PackageID   string
	GroupCellID string
}

type CollectedLinesDiff struct {
	ProductID string
	Quantity  float64
	Collected float64
	Reason    int32
}

type GeneralData struct {
	SuborderID        string
	IsNeedToPay       bool
	ShopNumber        int32
	PickerID          string
	DeviceID          string
	AppVersion        string
	SheetID           string
	IsRepeatPay       bool
	IsPartnerAssembly bool
}

type OrderLine struct {
	ProductID        string
	Barcode          string
	ManufacturerID   string
	DateManufactured int64 // unix.
	Quantity         float64
	IsGreenPrice     bool
	Warehouse        int32
	PartnerPrice     float64
}

type AssemblyPrepareResult struct {
	VerificationResult int
}
