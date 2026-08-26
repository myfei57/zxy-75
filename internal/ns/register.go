package ns

func (n *Namespace) Lookup(kind, id string) bool {
	_, ok := n.st.Get("ns/" + kind + "/" + id)
	return ok
}

func (n *Namespace) List(kind string) []string {
	ids := []string{}
	for _, key := range n.st.Keys() {
		prefix := "ns/" + kind + "/"
		if len(key) > len(prefix) && key[:len(prefix)] == prefix {
			ids = append(ids, key[len(prefix):])
		}
	}
	return ids
}

func (n *Namespace) Count(kind string) int {
	count := 0
	for _, key := range n.st.Keys() {
		prefix := "ns/" + kind + "/"
		if len(key) > len(prefix) && key[:len(prefix)] == prefix {
			count++
		}
	}
	return count
}

func (n *Namespace) Delete(kind, id string) error {
	if !n.Lookup(kind, id) {
		return nil
	}
	return n.st.Delete("ns/" + kind + "/" + id)
}
