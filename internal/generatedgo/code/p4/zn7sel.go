package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN7SEL_ARG10find_rangeEPS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v87 int32
	_ = v87
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	if l0 == int32(18561072) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v13 = l0
	v15 = int32(0)
	goto L4
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	v24 = v22 & int32(3)
	if v24 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	return v103
L6:
	;
	v102 = base.B2i32(v100 < int32(0))
	if v100 < int32(0) {
		goto L47
	} else {
		goto L48
	}
L7:
	;
	if v21&int32(3) == v24 {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	goto L9
L9:
	;
	v34 = int32(1)
	if v21&v34 != 0 {
		goto L16
	} else {
		goto L17
	}
L10:
	;
	return v13
L11:
	;
	goto L12
L12:
	;
	v30 = int32(1)
	if v22&v30 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v33 = int32(-1)
	goto L15
L14:
	;
	v33 = v30
	goto L15
L15:
	;
	v100 = v33
	goto L6
L16:
	;
	v38 = v34
	goto L18
L17:
	;
	v38 = int32(-1)
	goto L18
L18:
	;
	if v21&int32(3) != 0 {
		v100 = v38
		goto L6
	} else {
		goto L19
	}
L19:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 8, 4)))
	if v44 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v73 = int32(12)
	v74 = v21 & v73
	v76 = v22 & v73
	if v76 != 0 {
		goto L34
	} else {
		goto L35
	}
L21:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	if v45 != v46 {
		goto L24
	} else {
		goto L25
	}
L22:
	;
	v55 = v41
	v56 = v42
	goto L23
L23:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 4)))
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 284, 4)))
	v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v43, v56, v55)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L31
	} else {
		goto L32
	}
L24:
	;
	if v45 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	if v45 != 0 {
		goto L20
	} else {
		goto L30
	}
L27:
	;
	v50 = int32(-1)
	goto L29
L28:
	;
	v50 = int32(1)
	goto L29
L29:
	;
	v100 = v50
	goto L6
L30:
	;
	v51 = int32(1)
	v55 = v41 + v51
	v56 = v42 + v51
	goto L23
L31:
	;
	return int32(0)
L32:
	;
	if v60 == int32(0) {
		goto L20
	} else {
		goto L33
	}
L33:
	;
	v100 = v60>>(uint(int32(31))%32) | int32(1)
	goto L6
L34:
	;
	if v74 == v76 {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	if v74 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L37:
	;
	return v13
L38:
	;
	goto L39
L39:
	;
	v80 = v22 & int32(4)
	if v74 == int32(0) {
		v100 = v80 - int32(2)
		goto L6
	} else {
		goto L40
	}
L40:
	;
	if v80 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v87 = int32(1)
	goto L43
L42:
	;
	v87 = int32(-1)
	goto L43
L43:
	;
	v100 = v87
	goto L6
L44:
	;
	return v13
L45:
	;
	goto L46
L46:
	;
	v100 = int32(2) - v21&int32(4)
	goto L6
L47:
	;
	v103 = v13
	goto L49
L48:
	;
	v103 = v15
	goto L49
L49:
	;
	if v100 < int32(0) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v106 = int32(32)
	goto L52
L51:
	;
	v106 = int32(28)
	goto L52
L52:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13+v106)), 0, 4)))
	if v108 != int32(18561072) {
		v13 = v108
		v15 = v103
		goto L4
	} else {
		goto L53
	}
L53:
	;
	goto L5
}
