package enums

import "strings"

type Permission int

const (
	PermissionBorrow Permission = 1 << iota
	PermissionReturn
	PermissionReserve
	PermissionAddBook
	PermissionRemoveBook
	PermissionManageMembers
)

const (
	PermissionNone    Permission = 0
	PermissionStudent            = PermissionBorrow | PermissionReturn
	PermissionTeacher            = PermissionStudent | PermissionReserve
	PermissionAll                = PermissionTeacher |
		PermissionAddBook |
		PermissionRemoveBook |
		PermissionManageMembers
)

func (p Permission) name() string {
	switch p {
	case PermissionBorrow:
		return "Borrow"
	case PermissionReturn:
		return "Return"
	case PermissionReserve:
		return "Reserve"
	case PermissionAddBook:
		return "AddBook"
	case PermissionRemoveBook:
		return "RemoveBook"
	case PermissionManageMembers:
		return "ManageMembers"
	default:
		return "Unknown"
	}
}

func (p Permission) String() string {
	var permissions strings.Builder
	permissions.WriteString("[ ")
	perms := p.PermissionArr()
	for i, p := range perms {
		if i > 0 {
			permissions.WriteString(" | ")
		}
		permissions.WriteString(p.name())
	}

	if len(perms) > 0 {
		permissions.WriteString(" ")
	}
	permissions.WriteString("]")

	return permissions.String()
}

func DefaultPermissionsForRole(role MemberRole) Permission {
	switch role {
	case Student:
		return PermissionStudent
	case Teacher:
		return PermissionTeacher
	case Librarian:
		return PermissionAll
	default:
		return PermissionNone
	}
}

func (p Permission) Has(permission Permission) bool {
	return p&permission != 0
}

func (p Permission) PermissionArr() []Permission {
	allPerms := []Permission{
		PermissionBorrow,
		PermissionReturn,
		PermissionReserve,
		PermissionAddBook,
		PermissionRemoveBook,
		PermissionManageMembers,
	}

	res := make([]Permission, 0, len(allPerms))

	for _, perm := range allPerms {
		if p.Has(perm) {
			res = append(res, perm)
		}
	}

	return res
}
