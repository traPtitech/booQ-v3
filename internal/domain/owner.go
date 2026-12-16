package domain

type OwnerKind string

const (
	OwnerUser  OwnerKind = "user"
	OwnerGroup OwnerKind = "group"
)

type OwnerRef struct {
	Kind OwnerKind
	ID   string
}

type User struct {
	TraQID string
}

type Group struct {
	ID       string
	AdminIDs []string
}
