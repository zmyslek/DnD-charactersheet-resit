package domain
//EquipmentRepository provides lookup access to equipment data
type EquipmentRepository interface {
	//GetByName returns the equipment name matching requested value
	GetByName(name string) (*Equipment, error)
}