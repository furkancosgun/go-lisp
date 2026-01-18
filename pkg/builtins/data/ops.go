package data

import (
	"go-lisp/pkg/core"
)

// --- Vectors ---

type VectorFunction struct{}

func (f *VectorFunction) Apply(args []core.Value) (core.Value, error) {
	return &core.VectorValue{Elements: args}, nil
}

type VectorGetFunction struct{}

func (f *VectorGetFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for vector-get (vector index)")
	}

	vec, ok := args[0].(*core.VectorValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected vector as first argument")
	}

	idx, ok := args[1].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number as index")
	}

	i := int(idx.Val)
	if i < 0 || i >= len(vec.Elements) {
		return nil, core.NewRuntimeError("Index out of bounds")
	}

	return vec.Elements[i], nil
}

type VectorSetFunction struct{}

func (f *VectorSetFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for vector-set! (vector index value)")
	}

	vec, ok := args[0].(*core.VectorValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected vector as first argument")
	}

	idx, ok := args[1].(*core.NumberValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected number as index")
	}

	i := int(idx.Val)
	if i < 0 || i >= len(vec.Elements) {
		return nil, core.NewRuntimeError("Index out of bounds")
	}

	vec.Elements[i] = args[2]
	return vec, nil // Return the vector
}

// --- Maps ---

type HashMapFunction struct{}

func (f *HashMapFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args)%2 != 0 {
		return nil, core.NewRuntimeError("Expected even number of arguments for hash-map (key value ...)")
	}

	data := make(map[string]core.Value)
	for i := 0; i < len(args); i += 2 {
		key, ok := args[i].(*core.StringValue)
		if !ok {
			return nil, core.NewRuntimeError("Expected string key for hash-map")
		}
		data[key.Val] = args[i+1]
	}

	return &core.MapValue{Data: data}, nil
}

type MapGetFunction struct{}

func (f *MapGetFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 2 {
		return nil, core.NewRuntimeError("Expected 2 arguments for map-get (map key)")
	}

	m, ok := args[0].(*core.MapValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected map as first argument")
	}

	var keyStr string
	if s, ok := args[1].(*core.StringValue); ok {
		keyStr = s.Val
	} else if sym, ok := args[1].(*core.SymbolValue); ok {
		keyStr = sym.Val
	} else {
		return nil, core.NewRuntimeError("Expected string or symbol key")
	}

	val, exists := m.Data[keyStr]
	if !exists {
		return &core.ListValue{Elements: []core.Value{}}, nil
	}

	return val, nil
}

type MapSetFunction struct{}

func (f *MapSetFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 3 {
		return nil, core.NewRuntimeError("Expected 3 arguments for map-set! (map key value)")
	}

	m, ok := args[0].(*core.MapValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected map as first argument")
	}

	var keyStr string
	if s, ok := args[1].(*core.StringValue); ok {
		keyStr = s.Val
	} else if sym, ok := args[1].(*core.SymbolValue); ok {
		keyStr = sym.Val
	} else {
		return nil, core.NewRuntimeError("Expected string or symbol key")
	}

	m.Data[keyStr] = args[2]
	return m, nil
}

// --- Extended Hash Map Functions (Phase 5) ---

type MakeHashFunction struct{}

func (f *MakeHashFunction) Apply(args []core.Value) (core.Value, error) {
	return (&HashMapFunction{}).Apply(args)
}

type HashGetFunction struct{}

func (f *HashGetFunction) Apply(args []core.Value) (core.Value, error) {
	return (&MapGetFunction{}).Apply(args)
}

type HashSetFunction struct{}

func (f *HashSetFunction) Apply(args []core.Value) (core.Value, error) {
	return (&MapSetFunction{}).Apply(args)
}

type HashKeysFunction struct{}

func (f *HashKeysFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for hash-keys")
	}
	m, ok := args[0].(*core.MapValue)
	if !ok {
		return nil, core.NewRuntimeError("Expected hash map for hash-keys")
	}

	var keys []core.Value
	for k := range m.Data {
		keys = append(keys, &core.StringValue{Val: k})
	}
	return &core.ListValue{Elements: keys}, nil
}

type IsHashFunction struct{}

func (f *IsHashFunction) Apply(args []core.Value) (core.Value, error) {
	if len(args) != 1 {
		return nil, core.NewRuntimeError("Expected 1 argument for hash?")
	}
	_, ok := args[0].(*core.MapValue)
	return &core.BooleanValue{Val: ok}, nil
}
