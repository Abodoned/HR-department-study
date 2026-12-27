package businescore

type Employ struct {
	Id        int
	Fullname  string
	Postition string
}

func MakeEmploy(id int, name string, pos string) *Employ {
	return &Employ{
		Id:        id,
		Fullname:  name,
		Postition: pos,
	}
}
