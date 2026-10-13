package permission

type Permission string

const (
	UserCreate Permission = "user.create"
	UserRead   Permission = "user.read"
	UserList   Permission = "user.list"
	Manage     Permission = "permission.manage"
)

type definition struct {
	RequiresResource bool
}

var permissionDefs = map[Permission]definition{
	UserCreate: {RequiresResource: false},
	UserRead:   {RequiresResource: false},
	UserList:   {RequiresResource: false},
	Manage:     {RequiresResource: false},
}

func (p Permission) IsValid() bool {
	_, ok := permissionDefs[p]
	return ok
}

func (p Permission) RequiresResource() bool {
	if def, ok := permissionDefs[p]; ok {
		return def.RequiresResource
	}
	return false
}
