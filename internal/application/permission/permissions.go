package permission

type Permission string

const (
	UserCreate Permission = "user.create"
	UserRead   Permission = "user.read"
	UserDelete Permission = "user.delete"

	Manage Permission = "permission.manage"

	ProjectCreate Permission = "project.create"
	ProjectRead   Permission = "project.read"
	ProjectDelete Permission = "project.delete"
	ProjectClock  Permission = "project.clock"

	EventCreate Permission = "event.create"
	EventRead   Permission = "event.read"
	EventDelete Permission = "event.delete"
)

type definition struct {
	RequiresResource bool
}

var permissionDefs = map[Permission]definition{
	UserCreate:    {RequiresResource: false},
	UserRead:      {RequiresResource: false},
	UserDelete:    {RequiresResource: false},
	Manage:        {RequiresResource: false},
	ProjectCreate: {RequiresResource: false},
	ProjectRead:   {RequiresResource: false},
	ProjectDelete: {RequiresResource: false},
	EventCreate:   {RequiresResource: false},
	EventRead:     {RequiresResource: false},
	EventDelete:   {RequiresResource: false},
	ProjectClock:  {RequiresResource: true},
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
