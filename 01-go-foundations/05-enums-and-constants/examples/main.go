package main

import (
	"fmt"

	lacs "github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/examples/library_access_control_system"
	"github.com/Sagarmikeylevi/LLD-With-Go/01-go-foundations/05-enums-and-constants/examples/library_access_control_system/enums"
)

func main() {
	m1, err := lacs.NewMember("m-1", "sagar", enums.Student)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(m1.View())

	m1.GrantPermission(enums.PermissionReserve)

	fmt.Println(m1.View())

	m1.RevokePermission(enums.PermissionBorrow)
	m1.RevokePermission(enums.PermissionAll)

	fmt.Println(m1.View())
}
