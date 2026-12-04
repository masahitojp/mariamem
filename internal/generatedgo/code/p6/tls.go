package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TlsSessionCacheGetAndWrLock(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v108 int64
	_ = v108
	var v109 int64
	_ = v109
	var v113 int64
	_ = v113
	var v114 int64
	_ = v114
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v177 int32
	_ = v177
	v13 = m.G0
	v15 = v13 + int32(-64)
	m.G0 = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
	v20 = F_wc_Md5Hash(m, l0, int32(32), v15)
	mBase = m.M
	if v20 != 0 {
		v177 = v20
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v177
L2:
	;
	m.G0 = v15 - int32(-64)
	goto L1
L3:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v27 = int32(8)
	v33 = base.I32_rem_u_s(int32(base.Ui32((v21^base.I32_rotr(v21, int32(16)))&int32(-16711936))>>(uint(v27)%32))^base.I32_rotr(v21, v27), int32(11))
	goto L6
L4:
	;
	if v37 != 0 {
		v177 = int32(-313)
		goto L2
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v37 = F_wc_LockMutex(m, int32(18972976))
	mBase = m.M
	goto L4
L8:
	;
	v45 = v33 * int32(656)
	v46 = int32(18973008) + v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if base.Ui32(int32(2)) < base.Ui32(v47) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v50 = int32(-1)
	goto L11
L10:
	;
	v50 = int32(0)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v50
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v59 = v52&int32(3) | v47&(v55^int32(-1))
	if int32(0) < v59 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v177 = int32(0)
	goto L2
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v33
	goto L12
L14:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
	if base.Ui32(v63-int32(4)) < base.Ui32(int32(-3)) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v143 != 0 {
		goto L13
	} else {
		goto L30
	}
L17:
	;
	v70 = int32(2)
	goto L19
L18:
	;
	v70 = v63 - int32(1)
	goto L19
L19:
	;
	v84 = v70
	v86 = v59 + int32(1)
	goto L20
L20:
	;
	v93 = v45 + int32(18973016) + v84*int32(216)
	v94 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 100, 1))))
	if v94 != int32(32) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L16
L22:
	;
	if v84 <= int32(0) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 56, 1))))
	if v97 != l3 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 68, 8)))
	v100 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(84))), 0, 8)))
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(16))), 0, 8)))
	v108 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 76, 8)))
	v109 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(92))), 0, 8)))
	v114 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 8)))
	if v99^v100|(v104^v105)|(v108^v109|(v113^v114)) != int64(0) {
		goto L22
	} else {
		goto L25
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v93
	goto L13
L26:
	;
	v126 = int32(2)
	goto L28
L27:
	;
	v126 = v84 - int32(1)
	goto L28
L28:
	;
	v127 = int32(1)
	v128 = v86 - v127
	if v127 < v128 {
		v84 = v126
		v86 = v128
		goto L20
	} else {
		goto L29
	}
L29:
	;
	goto L21
L30:
	;
	v145 = F_wc_UnLockMutex(m, int32(18972976))
	mBase = m.M
	goto L12
}
