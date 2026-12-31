package model

import "errors"

// авторизация
var (
	ErrInvalidCredentials = errors.New("invalid login or password")
	ErrUserInactive       = errors.New("user account is inactive")
)

// Работа с картинками
var (
	ErrMaxItemImagesReached = errors.New("maximum number of images reached")
	ErrItemImageNotFound    = errors.New("item image not found")
	ErrInvalidImageType     = errors.New("unsupported image format (allowed: jpeg, png, webp)")
	ErrImageTooLarge        = errors.New("image file too large")
)

// Массовая генерация ячеек
var (
	ErrInvalidAxesRange   = errors.New("invalid axes range")
	ErrBatchLimitExceeded = errors.New("batch cells limit exceeded")
	ErrCellNotEmpty       = errors.New("cannot delete cell with active stock or containers")
	ErrNoCellsInRange     = errors.New("no cells found in specified range")
)

// Работа с остатками
var (
	ErrInsufficientStock           = errors.New("insufficient stock balance")
	ErrLocationReserved            = errors.New("location or item is reserved by an active picking task")
	ErrCellNotAllowedIn            = errors.New("cell does not allow incoming movements")
	ErrCellNotAllowedOut           = errors.New("cell does not allow outgoing movements")
	ErrZoneNotAllowedOut           = errors.New("outgoing movements from DISPATCH zone are forbidden")
	ErrCellZoneMismatch            = errors.New("cell does not belong to specified warehouse/zone")
	ErrZoneWhsMismatch             = errors.New("zone does not belong to specified warehouse")
	ErrInvalidMovement             = errors.New("invalid movement parameters")
	ErrContainerNotRoot            = errors.New("container must be a root container (parent_id = 0)")
	ErrContainerHasCell            = errors.New("container is already placed in a cell/zone")
	ErrContainerNoCell             = errors.New("container is not placed in any cell/zone")
	ErrCyclicNesting               = errors.New("cyclic container nesting detected")
	ErrCellRequiredInAddressedZone = errors.New("cell is required in addressed zone")
)
