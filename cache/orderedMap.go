package cache

type omap[K comparable, V any] struct {
	keys  []K
	value map[K]V
}

func newOmap[K comparable, V any]() *omap[K, V] {
	return &omap[K, V]{
		keys:  make([]K, 0),
		value: make(map[K]V),
	}
}

func (m *omap[K, V]) set(key K, value V) {
	if _, exists := m.value[key]; !exists {
		m.keys = append(m.keys, key)
	}
	m.value[key] = value
}

func (m *omap[K, V]) get(key K) (V, bool) {
	val, ok := m.value[key]
	return val, ok
}

func (m *omap[K, V]) clear() {
	m.keys = nil
	m.value = make(map[K]V)
}

func (m *omap[K, V]) len() int {
	return len(m.keys)
}

func (m *omap[K, V]) moveToFront(key K) {
	if _, exists := m.value[key]; exists {
		val := m.value[key]

		m.keys = append([]K{key}, m.keys...)
		m.value[key] = val
	}
}

func (m *omap[K, V]) setFront(key K, value V) {

}

func (m *omap[K, V]) lastKey() (K, bool) {
	if len(m.keys) == 0 {
		var zero K
		return zero, false
	}
	return m.keys[m.len()-1], true
}

func (m *omap[K, V]) delete(key K) {
	
}
