package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL27innodb_get_binlog_file_listP11st_mem_root(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int64
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int64
	_ = v26
	var v29 int32
	_ = v29
	var v31 int64
	_ = v31
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v85 int64
	_ = v85
	var v86 int64
	_ = v86
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	v2 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(4048)
	m.G0 = v10
	v13 = v10 + int32(4040)
	v15 = v10 + int32(4032)
	v16 = int32(27587176)
	v17 = F___pthread_mutex_lock(m, v16)
	mBase = m.M
	v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27587352, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = v19
	v22 = F___pthread_mutex_unlock(m, v16)
	mBase = m.M
	v23 = int32(27612396)
	v24 = F___pthread_mutex_lock(m, v23)
	mBase = m.M
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27612440, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v26
	v29 = F___pthread_mutex_unlock(m, v23)
	mBase = m.M
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8)))
	if v31 == int64(-1) {
		v37 = int32(1)
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v10 + int32(4048)
	return v104
L2:
	;
	if v37 != 0 {
		v104 = v2
		goto L1
	} else {
		goto L4
	}
L3:
	;
	v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	v37 = base.B2i32(v34 == int64(-1))
	goto L2
L4:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4040, 8)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4032, 8)))
	if base.Ui64(v40) <= base.Ui64(v41) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v48 = v10 + int32(4028)
	v49 = v40
	goto L8
L6:
	;
	v90 = v10 + int32(4028)
	goto L7
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4))) = int32(0)
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4028, 4)))
	v104 = v97
	goto L1
L8:
	;
	v53 = F_alloc_root(m, l0, int32(24))
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v90 = v53
	goto L7
L10:
	;
	return int32(0)
L11:
	;
	if v53 == int32(0) {
		v104 = v2
		goto L1
	} else {
		goto L12
	}
L12:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = v49
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612236, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v61
	v67 = F_snprintf(m, v10+int32(16), int32(4000), int32(8708570), v10)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	v71 = F_strlen(m, v10+int32(16))
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4))) = v71
	v75 = F_alloc_root(m, l0, v71+int32(1))
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if v75 == int32(0) {
		v104 = v2
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v81 = F___stpcpy(m, v75, v10+int32(16))
	mBase = m.M
	goto L16
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4))) = v53
	v85 = v49 + int64(1)
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4032, 8)))
	if base.Ui64(v85) <= base.Ui64(v86) {
		v48 = v53
		v49 = v85
		goto L8
	} else {
		goto L17
	}
L17:
	;
	goto L9
}
func F__ZL27innodb_sys_tablespaces_initPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(12615)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18752016)
	return int32(0)
}
