package computer_extension_attributes

// ComputerExtensionAttribute.dataType constants.
const (
	DataTypeString   = "STRING"
	DataTypeInteger  = "INTEGER"
	DataTypeDateTime = "DATE_TIME"

	// Also accepted by the server but missing from the OpenAPI enum.
	DataTypeStringMixedCase = "String"
	DataTypeDate            = "DATE"
)

// ComputerExtensionAttribute.inputType constants.
const (
	InputTypeText   = "TEXT"
	InputTypePopup  = "POPUP"
	InputTypeScript = "SCRIPT"
	InputTypeLdap   = "LDAP"

	// InputTypeDirectoryServiceAttributeMapping is missing from the OpenAPI enum.
	InputTypeDirectoryServiceAttributeMapping = "DIRECTORY_SERVICE_ATTRIBUTE_MAPPING"
)

// ComputerExtensionAttribute.inventoryDisplayType constants.
const (
	InventoryDisplayTypeGeneral             = "GENERAL"
	InventoryDisplayTypeHardware            = "HARDWARE"
	InventoryDisplayTypeOperatingSystem     = "OPERATING_SYSTEM"
	InventoryDisplayTypeUserAndLocation     = "USER_AND_LOCATION"
	InventoryDisplayTypePurchasing          = "PURCHASING"
	InventoryDisplayTypeExtensionAttributes = "EXTENSION_ATTRIBUTES"
)

var validDataTypes = map[string]struct{}{
	DataTypeString:   {},
	DataTypeInteger:  {},
	DataTypeDateTime: {},

	DataTypeStringMixedCase: {},
	DataTypeDate:            {},
}

var validInputTypes = map[string]struct{}{
	InputTypeText:   {},
	InputTypePopup:  {},
	InputTypeScript: {},
	InputTypeLdap:   {},
	InputTypeDirectoryServiceAttributeMapping: {},
}

var validInventoryDisplayTypes = map[string]struct{}{
	InventoryDisplayTypeGeneral:             {},
	InventoryDisplayTypeHardware:            {},
	InventoryDisplayTypeOperatingSystem:     {},
	InventoryDisplayTypeUserAndLocation:     {},
	InventoryDisplayTypePurchasing:          {},
	InventoryDisplayTypeExtensionAttributes: {},
}
