package enums

type MemberRole int

const (
	Unknown MemberRole = iota
	Student
	Teacher
	Librarian
	totalRoles
)

func (mr MemberRole) String() string {
	switch mr {
	case Student:
		return "Student"
	case Teacher:
		return "Teacher"
	case Librarian:
		return "Librarian"
	default:
		return "Unknown"
	}
}

func (mr MemberRole) IsValid() bool {
	return mr > Unknown && mr < totalRoles
}
