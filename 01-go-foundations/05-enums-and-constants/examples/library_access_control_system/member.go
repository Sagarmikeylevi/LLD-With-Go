package libraryaccesscontrolsystem

import (
	"errors"
	"fmt"

	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/examples/library_access_control_system/enums"
)

type Member struct {
	ID         string
	Name       string
	Role       enums.MemberRole
	Permission enums.Permission
}

func NewMember(id, name string, role enums.MemberRole) (*Member, error) {
	if !role.IsValid() {
		return nil, errors.New("invalid role")
	}

	return &Member{
		ID:         id,
		Name:       name,
		Role:       role,
		Permission: enums.DefaultPermissionsForRole(role),
	}, nil
}

func (m *Member) View() string {
	return fmt.Sprintf("ID: %s\nName: %s\nRole: %s\nPermissions: %s", m.ID, m.Name, m.Role.String(), m.Permission.String())
}

func (m *Member) GrantPermission(permission enums.Permission) {
	m.Permission = m.Permission | permission
}

func (m *Member) RevokePermission(permission enums.Permission) {
	m.Permission = m.Permission &^ permission
}
