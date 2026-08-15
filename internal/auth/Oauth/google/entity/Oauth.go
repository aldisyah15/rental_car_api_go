package entity

type name struct {
	Id       int
	Name     string
	UserName string
	Email    string
	Phone    string
	Password string
	Rule     string
}

type RespondFindUser struct {
	Username string
	Rule     string
}
