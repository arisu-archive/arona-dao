package battle

import (
	"fmt"
	"math"
	"reflect"

	memorypack "github.com/arisu-archive/memorypack-go/v2"
)

// DecodeLogicEffect decodes a MemoryPack-encoded LogicEffectDAO payload, rejecting trailing bytes and non-finite floats.
func DecodeLogicEffect(data []byte) (LogicEffectDAO, error) {
	var out LogicEffectDAO
	r := memorypack.NewReader(data)
	if err := r.ReadValue(&out); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("trailing %d unread bytes after decoding LogicEffectDAO", r.Remaining())
	}
	if err := validateFiniteFloats(reflect.ValueOf(out)); err != nil {
		return nil, err
	}
	return out, nil
}

// DecodeSkillLogic decodes a MemoryPack-encoded SkillLogicDAO payload, rejecting trailing bytes and non-finite floats.
func DecodeSkillLogic(data []byte) (SkillLogicDAO, error) {
	var out SkillLogicDAO
	r := memorypack.NewReader(data)
	if err := r.ReadValue(&out); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("trailing %d unread bytes after decoding SkillLogicDAO", r.Remaining())
	}
	if err := validateFiniteFloats(reflect.ValueOf(out)); err != nil {
		return nil, err
	}
	return out, nil
}

// DecodeSkillVisual decodes a MemoryPack-encoded SkillVisualDAO payload, rejecting trailing bytes and non-finite floats.
func DecodeSkillVisual(data []byte) (*SkillVisualDAO, error) {
	var out *SkillVisualDAO
	r := memorypack.NewReader(data)
	if err := r.ReadValue(&out); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("trailing %d unread bytes after decoding SkillVisualDAO", r.Remaining())
	}
	if err := validateFiniteFloats(reflect.ValueOf(out)); err != nil {
		return nil, err
	}
	return out, nil
}

func validateFiniteFloats(v reflect.Value) error {
	if !v.IsValid() {
		return nil
	}
	switch v.Kind() {
	case reflect.Float32, reflect.Float64:
		f := v.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Errorf("non-finite float value: %v", f)
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return validateFiniteFloats(v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if err := validateFiniteFloats(v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if err := validateFiniteFloats(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			if err := validateFiniteFloats(iter.Key()); err != nil {
				return err
			}
			if err := validateFiniteFloats(iter.Value()); err != nil {
				return err
			}
		}
	}
	return nil
}
