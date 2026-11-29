package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// Presets maps preset names to app ids, keeping the order presets were added in,
// because that is the order the list shows them and .upkeep.json stores them.
type Presets struct {
	names []string
	ids   map[string][]string
}

// NewPresets builds presets from name/ids pairs, in order.
func NewPresets(pairs ...any) Presets {
	var p Presets
	for i := 0; i+1 < len(pairs); i += 2 {
		p.Set(pairs[i].(string), pairs[i+1].([]string))
	}
	return p
}

func (p *Presets) Names() []string { return slices.Clone(p.names) }
func (p *Presets) Len() int        { return len(p.names) }

// Get returns the preset's app ids and whether it exists.
func (p *Presets) Get(name string) ([]string, bool) {
	ids, ok := p.ids[name]
	return ids, ok
}

func (p *Presets) Has(name string) bool {
	_, ok := p.ids[name]
	return ok
}

// Set replaces a preset's ids, adding it at the end when it's new.
func (p *Presets) Set(name string, ids []string) {
	if p.ids == nil {
		p.ids = map[string][]string{}
	}
	if _, ok := p.ids[name]; !ok {
		p.names = append(p.names, name)
	}
	p.ids[name] = slices.Clone(ids)
}

func (p *Presets) Delete(name string) {
	if _, ok := p.ids[name]; !ok {
		return
	}
	delete(p.ids, name)
	p.names = slices.DeleteFunc(p.names, func(n string) bool { return n == name })
}

// Rename keeps the preset in its place.
func (p *Presets) Rename(from, to string) {
	ids, ok := p.ids[from]
	if !ok || from == to {
		return
	}
	delete(p.ids, from)
	p.ids[to] = ids
	p.names[slices.Index(p.names, from)] = to
}

func (p Presets) Clone() Presets {
	c := Presets{names: slices.Clone(p.names), ids: make(map[string][]string, len(p.ids))}
	for name, ids := range p.ids {
		c.ids[name] = slices.Clone(ids)
	}
	return c
}

func (p Presets) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, name := range p.names {
		if i > 0 {
			buf.WriteByte(',')
		}
		key, _ := json.Marshal(name)
		ids := p.ids[name]
		if ids == nil {
			ids = []string{}
		}
		value, err := json.Marshal(ids)
		if err != nil {
			return nil, err
		}
		buf.Write(key)
		buf.WriteByte(':')
		buf.Write(value)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

func (p *Presets) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	open, err := decoder.Token()
	if err != nil {
		return err
	}
	if open == nil {
		*p = Presets{}
		return nil
	}
	if open != json.Delim('{') {
		return fmt.Errorf("presets must be an object")
	}
	*p = Presets{}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return err
		}
		var ids []string
		if err := decoder.Decode(&ids); err != nil {
			return err
		}
		p.Set(key.(string), ids)
	}
	_, err = decoder.Token()
	return err
}
