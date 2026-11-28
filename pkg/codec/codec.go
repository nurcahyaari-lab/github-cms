// Package codec turns values into file content and back.
package codec

import "encoding/json"

// Codec encodes a value to bytes and decodes it back.
// key is the file name without extension. Codecs may use it to fill the value.
type Codec[T any] interface {
	Encode(v T) ([]byte, error)
	Decode(key string, data []byte) (T, error)
}

// JSON stores a value as indented JSON.
type JSON[T any] struct{}

func (JSON[T]) Encode(v T) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func (JSON[T]) Decode(_ string, data []byte) (T, error) {
	var v T
	err := json.Unmarshal(data, &v)
	return v, err
}
