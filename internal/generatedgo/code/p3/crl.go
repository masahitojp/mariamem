package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_LoadCRL(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v100 int32
	_ = v100
	v5 = int32(0)
	v7 = m.G0
	v9 = v7 - int32(432)
	m.G0 = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4))) = v5
	if l0 == v5 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(432)
	return v100
L2:
	;
	v100 = int32(-173)
	goto L1
L3:
	;
	goto L4
L4:
	;
	v18 = F_wc_ReadDirFirst(m, v9, l1, v9+int32(428))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v81 = int32(1)
	if l3&v81 != 0 {
		goto L33
	} else {
		goto L34
	}
L6:
	;
	return int32(0)
L7:
	;
	if v18 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4)))
	if v22 == int32(0) {
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if l2 != int32(1) {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v32 = v22
	goto L13
L11:
	;
	goto L12
L12:
	;
	v58 = v22
	goto L24
L13:
	;
	v34 = F_strstr(m, v32, int32(8534907))
	mBase = m.M
	if v34 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v50 = F_wc_ReadDirNext(m, v9, l1, v9+int32(428))
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L6
	} else {
		goto L21
	}
L16:
	;
	v38 = F_strstr(m, v32, int32(8573854))
	mBase = m.M
	if v38 == int32(0) {
		goto L15
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	v41 = int32(0)
	v46 = F_ProcessFile(m, v41, v32, l2, int32(5), v41, v41, l0, int32(1))
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L6
	} else {
		goto L20
	}
L19:
	;
	goto L18
L20:
	;
	goto L15
L21:
	;
	if v50 != 0 {
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4)))
	if v52 != 0 {
		v32 = v52
		goto L13
	} else {
		goto L23
	}
L23:
	;
	goto L5
L24:
	;
	v60 = F_strstr(m, v58, int32(8572527))
	mBase = m.M
	if v60 != 0 {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L5
L26:
	;
	v61 = int32(0)
	v62 = int32(1)
	v67 = F_ProcessFile(m, v61, v58, v62, int32(5), v61, v61, l0, v62)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L6
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v71 = F_wc_ReadDirNext(m, v9, l1, v9+int32(428))
	mBase = m.M
	v72 = m.ExcPending
	if v72 != 0 {
		goto L6
	} else {
		goto L30
	}
L29:
	;
	goto L28
L30:
	;
	if v71 != 0 {
		goto L5
	} else {
		goto L31
	}
L31:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 428, 4)))
	if v73 != 0 {
		v58 = v73
		goto L24
	} else {
		goto L32
	}
L32:
	;
	goto L25
L33:
	;
	v84 = int32(-174)
	goto L35
L34:
	;
	v84 = v81
	goto L35
L35:
	;
	if v9 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v100 = v84
	goto L1
L37:
	;
	goto L36
L38:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
	if v88 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	F_closedir(m, v88)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(0)
	goto L37
}
