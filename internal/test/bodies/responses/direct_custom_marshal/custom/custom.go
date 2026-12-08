// Package custom holds a type with its own MarshalJSON, used through x-go-type.
package custom

import "encoding/json"

// Event serializes as {"kind":"custom","name":<Name>} whatever its fields are.
type Event struct {
	Name string
}

func (e Event) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]string{"kind": "custom", "name": e.Name})
}
