package businescore

import "sync"

type Company struct {
	Workers map[int]*Employ
	mu      sync.RWMutex
	NextId  int
}

func NewCompany() *Company {
	return &Company{
		Workers: make(map[int]*Employ),
	}
}

func (c *Company) NewEmploy(name string, pos string) Employ {
	employ := MakeEmploy(c.NextId, name, pos)
	c.mu.Lock()
	c.Workers[c.NextId] = employ
	c.NextId++
	c.mu.Unlock()
	return *employ
}
func (c *Company) ShowAllEmploy() []Employ {
	response := []Employ{}
	c.mu.RLock()
	for _, v := range c.Workers {
		response = append(response, *v)
	}
	c.mu.RUnlock()
	return response
}
func (c *Company) DeleteEmploy(id int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.Workers[id]; !ok {
		return ErrorEmployeNotFound
	}
	delete(c.Workers, id)
	return nil
}
