package p1

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZNK16Field_timestampf25pack_length_from_metadataEj(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = int32(1)
	return int32(base.Ui32(l1+v3)>>(uint(v3)%32)) + int32(4)
}
