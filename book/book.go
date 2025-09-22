package book

type Book struct {
	Title  string
	Author string
	Year   int
	Id     int
}

func (p *Book) GetTitle() string {
	return p.Title
}

func (p *Book) GetAuthor() string {
	return p.Author
}

func (p *Book) GetYear() int {
	return p.Year
}

func (p *Book) GetId() int {
	return p.Id
}

func (p *Book) SetId(id int) {
	p.Id = id
}
