package object

// Cell holds a variable that closures share with the scope that declared it.
// It is internal to the VM: programs only ever see the Value.
type Cell struct {
	Value Object
}

func (c *Cell) Type() ObjectType             { return c.Value.Type() }
func (c *Cell) Inspect() string              { return c.Value.Inspect() }
func (c *Cell) String() string               { return c.Value.String() }
func (c *Cell) GetMember(name string) Object { return c.Value.GetMember(name) }
func (c *Cell) SetMember(name string, value Object) Object {
	return c.Value.SetMember(name, value)
}
func (c *Cell) Equals(other Object) bool { return c.Value.Equals(other) }
