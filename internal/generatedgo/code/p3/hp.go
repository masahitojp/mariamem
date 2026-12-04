package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_hp_free(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	v2 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 317, 1))))
	if v2 == int32(0) {
		v5 = int32(27750472)
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4)))
		v9 = l0 + int32(320)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		if v14 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v13
			v16 = v7
		} else {
			v16 = v13
		}
		if v13 != 0 {
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v17
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750472, 0, 4))) = v16
		v22 = int32(18968632)
		v23 = F___pthread_mutex_lock(m, v22)
		mBase = m.M
		v24 = int32(18999864)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4)))
		v27 = F_list_delete(m, v26, l0+int32(200))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999864, 0, 4))) = v27
		v30 = F___pthread_mutex_unlock(m, v22)
		mBase = m.M
		v33 = F_pthread_mutex_destroy(m, l0+int32(212))
		mBase = m.M
	} else {
	}
	F_hp_clear(m, l0)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		return
	} else {
		v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		F_my_free(m, v36)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return
		} else {
			F_my_free(m, l0)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return
			} else {
				return
			}
		}
	}
}
func F_hp_get_new_block(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v119 int32
	_ = v119
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v142 int32
	_ = v142
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v174 int32
	_ = v174
	var v181 int32
	_ = v181
	var v188 int32
	_ = v188
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v211 int32
	_ = v211
	var v218 int32
	_ = v218
	var v223 int32
	_ = v223
	v4 = int32(0)
	v12 = l1 + int32(4)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v13 == v4 {
		v35 = v4
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 68, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v46 = v35 - int32(1)
	if v35 == v13 {
		goto L7
	} else {
		goto L8
	}
L2:
	;
	v19 = v4
	v20 = v12
	goto L3
L3:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v26 != 0 {
		v35 = v19
		goto L1
	} else {
		goto L5
	}
L4:
	;
	v35 = v13
	goto L1
L5:
	;
	v30 = v19 + int32(1)
	if v13 != v30 {
		v19 = v30
		v20 = v20 + int32(12)
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	v48 = v35
	goto L9
L8:
	;
	v48 = v46
	goto L9
L9:
	;
	v51 = v42*v43 + v48<<(uint(int32(9))%32)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
	if base.Ui32(v53) < base.Ui32(v51) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v55 = v51
	goto L12
L11:
	;
	v55 = v53
	goto L12
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v55
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27750484, 0, 4)))
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 317, 1))))
	if v61 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v62 = int32(65552)
	goto L15
L14:
	;
	v62 = int32(16)
	goto L15
L15:
	;
	v63 = F_my_malloc(m, v55, v62)
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	return int32(0)
L17:
	;
	if v63 == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	return int32(1)
L19:
	;
	goto L20
L20:
	;
	if v35 == int32(0) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v63
	return int32(0)
L22:
	;
	goto L23
L23:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
	if v79 != v35 {
		goto L25
	} else {
		goto L26
	}
L24:
	;
	v103 = v12 + v35*int32(12)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4))) = v104 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+(int32(128)-v104)<<(uint(int32(2))%32))), 0, 4))) = v99
	if v46 == int32(0) {
		v223 = v99
		goto L28
	} else {
		goto L29
	}
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+v35*int32(12))), 8, 4)))
	v99 = v63
	v100 = v84
	goto L24
L26:
	;
	goto L27
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4))) = v35 + int32(1)
	v90 = v12 + v35*int32(12)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(127)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v63
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 8, 4))) = v63
	v99 = v63 + int32(512)
	v100 = v63
	goto L24
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v223
	return int32(0)
L29:
	;
	v119 = v46 & int32(3)
	if v119 != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v130 = v119
	v131 = v35*int32(12) + l1 - int32(8)
	v132 = v99
	goto L33
L31:
	;
	v154 = v99
	v157 = v46
	goto L32
L32:
	;
	if base.Ui32(v35-int32(2)) < base.Ui32(int32(3)) {
		v223 = v154
		goto L28
	} else {
		goto L36
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131+int32(8))), 0, 4))) = v132
	v142 = v132 + int32(512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v142
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 0, 4))) = int32(127)
	v149 = v130 - int32(1)
	if v149 != 0 {
		v130 = v149
		v131 = v131 - int32(12)
		v132 = v142
		goto L33
	} else {
		goto L35
	}
L34:
	;
	v154 = v142
	v157 = v119 ^ int32(-1) + v35
	goto L32
L35:
	;
	goto L34
L36:
	;
	v170 = v157*int32(12) + l1 - int32(32)
	v171 = v154
	v174 = v157
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(44))), 0, 4))) = v171
	v181 = v171 + int32(512)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v181
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(32))), 0, 4))) = v181
	v188 = int32(127)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(36))), 0, 4))) = v188
	v191 = v171 + int32(1024)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(20))), 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(24))), 0, 4))) = v188
	v201 = v171 + int32(1536)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 0, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(8))), 0, 4))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(12))), 0, 4))) = v188
	v211 = v171 + int32(2048)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4))) = v211
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 4))) = v188
	v218 = v174 - int32(4)
	if v218 != 0 {
		v170 = v170 - int32(48)
		v171 = v211
		v174 = v218
		goto L37
	} else {
		goto L39
	}
L38:
	;
	v223 = v211
	goto L28
L39:
	;
	goto L38
}
