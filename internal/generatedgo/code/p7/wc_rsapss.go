package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RsaPSS_CheckPadding_ex2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v58 int32
	_ = v58
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	v15 = int32(-173)
	v19 = l4 - int32(1)
	if base.Ui32(v19) <= base.Ui32(int32(19)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l0 == int32(0) {
		v103 = v15
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19<<(uint(int32(2))%32)+int32(15990304))), 0, 4)))
	v27 = v26
	goto L4
L3:
	;
	v27 = v15
	goto L4
L4:
	;
	goto L1
L5:
	;
	m.G0 = v13 + int32(144)
	return v103
L6:
	;
	if l2 == int32(0) {
		v103 = v15
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v27 < int32(0) {
		v103 = v15
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if l1 != v27 {
		v103 = v15
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if l5 == int32(-1) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v50 = int32(-250)
	if base.Ui32(l1^int32(-1)) < base.Ui32(v48) {
		v103 = v50
		goto L5
	} else {
		goto L22
	}
L11:
	;
	if l6 == int32(1024) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v44 = int32(-250)
	if l1 < l5 {
		v103 = v44
		goto L5
	} else {
		goto L20
	}
L14:
	;
	v40 = int32(62)
	goto L16
L15:
	;
	v40 = l1
	goto L16
L16:
	;
	if l1 == int32(64) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	v43 = v40
	goto L19
L18:
	;
	v43 = l1
	goto L19
L19:
	;
	v48 = v43
	goto L10
L20:
	;
	if l5 < int32(-1) {
		v103 = v44
		goto L5
	} else {
		goto L21
	}
L21:
	;
	v48 = l5
	goto L10
L22:
	;
	v54 = l1 + v48
	if l3 != v54 {
		v103 = v50
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v58 = v54 + int32(8)
	if base.Ui32(int32(136)) < base.Ui32(v58) {
		v103 = int32(-132)
		goto L5
	} else {
		goto L24
	}
L24:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = int64(0)
	v64 = v13 | int32(8)
	if l1 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	base.MemoryCopy(m, v64, l0, l1)
	goto L27
L26:
	;
	goto L27
L27:
	;
	if v48 != 0 {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	base.MemoryCopy(m, l1+v64, l2, v48)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v70 = F_wc_Hash_ex(m, l4, v13, v58, v13, l1, int32(0), int32(-2))
	mBase = m.M
	goto L31
L31:
	;
	if v70 != 0 {
		v103 = v70
		goto L5
	} else {
		goto L32
	}
L32:
	;
	v72 = int32(0)
	if l1 == v72 {
		v98 = v72
		goto L34
	} else {
		goto L35
	}
L33:
	;
	if v98 != 0 {
		goto L42
	} else {
		goto L43
	}
L34:
	;
	goto L33
L35:
	;
	v79 = v13
	v80 = l2 + v48
	v81 = l1
	goto L36
L36:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
	v86 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 1))))
	if v85 == v86 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v98 = v85 - v86
	goto L34
L38:
	;
	v88 = int32(1)
	v93 = v81 - v88
	if v93 != 0 {
		v79 = v79 + v88
		v80 = v80 + v88
		v81 = v93
		goto L36
	} else {
		goto L41
	}
L39:
	;
	goto L40
L40:
	;
	goto L37
L41:
	;
	v98 = v72
	goto L34
L42:
	;
	v101 = int32(-193)
	goto L44
L43:
	;
	v101 = v72
	goto L44
L44:
	;
	v103 = v101
	goto L5
}
