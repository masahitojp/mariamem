package p1

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_OPENSSL_memdup(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	v5 = int32(0)
	if l0 == v5 {
		v17 = v5
		return v17
	} else {
		if base.Ui32(int32(2147483646)) < base.Ui32(l1) {
			v17 = v5
			return v17
		} else {
			v10 = F_wolfSSL_Malloc(m, l1)
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v10 == int32(0) {
					v17 = v5
				} else {
					if l1 != 0 {
						base.MemoryCopy(m, v10, l0, l1)
					} else {
					}
					v17 = v10
				}
				return v17
			}
		}
	}
}
