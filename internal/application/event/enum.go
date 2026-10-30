package event

type Type string

const (
	NationalHoliday  Type = "NATIONAL_HOLIDAY"
	MunicipalHoliday Type = "MUNICIPAL_HOLIDAY"
	Vacation         Type = "VACATION"
)

var validTypes = map[Type]struct{}{
	NationalHoliday:  {},
	MunicipalHoliday: {},
	Vacation:         {},
}

func (t Type) IsPersonal() bool {
	return t == Vacation
}

func (t Type) IsValid() bool {
	_, ok := validTypes[t]
	return ok
}
