package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN5trx_t21bulk_insert_apply_lowEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v27 int64
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v69 int64
	_ = v69
	var v71 int64
	_ = v71
	var v75 int64
	_ = v75
	var v78 int64
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v92 int64
	_ = v92
	var v94 int64
	_ = v94
	var v95 int64
	_ = v95
	var v103 int64
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v163 int32
	_ = v163
	var v165 int32
	_ = v165
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v202 int32
	_ = v202
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	v16 = l0 + int32(1756)
	if v14 != v16 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v202
L2:
	;
	v19 = v14
	goto L5
L3:
	;
	goto L4
L4:
	;
	v202 = int32(0)
	goto L1
L5:
	;
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 8)))
	if int64(0) <= v27 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L4
L7:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
	if v153 != 0 {
		goto L53
	} else {
		goto L54
	}
L8:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	if v30 == int32(0) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 16, 4)))
	v34 = F__ZN16row_merge_bulk_t14write_to_tableEP12dict_table_tP5trx_t(m, v30, v33, l0)
	mBase = m.M
	v37 = m.ExcPending
	if v37 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	return int32(0)
L11:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4)))
	if v38 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v39 = F__ZN16row_merge_bulk_tD2Ev(m, v38)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 40, 4))) = v53
	if v34 == v53 {
		goto L7
	} else {
		goto L20
	}
L15:
	;
	if v39 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L16:
	;
	goto L14
L17:
	;
	F_dlfree(m, v39)
	mBase = m.M
	goto L16
L18:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v44 == int32(0) {
		goto L17
	} else {
		goto L19
	}
L19:
	;
	v48 = F_malloc_usable_size(m, v39)
	mBase = m.M
	v51 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v48))
	goto L17
L20:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = int64(-1)
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1752, 4)))
	if v16 != v59 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v63 = v59
	v69 = int64(-1)
	goto L24
L22:
	;
	goto L23
L23:
	;
	v149 = F__ZN5trx_t8rollbackEPKy(m, l0, v12+int32(8))
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L10
	} else {
		goto L51
	}
L24:
	;
	v71 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 8)))
	if v71 < int64(0) {
		goto L26
	} else {
		goto L27
	}
L25:
	;
	goto L23
L26:
	;
	v75 = v71 & int64(72057594037927935)
	if base.Ui64(v75) < base.Ui64(v69) {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	v103 = v69
	goto L28
L28:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 4, 4)))
	if v105 != 0 {
		goto L41
	} else {
		goto L42
	}
L29:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 8))) = v75
	v78 = v75
	goto L31
L30:
	;
	v78 = v69
	goto L31
L31:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4)))
	if v79 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v80 = F__ZN16row_merge_bulk_tD2Ev(m, v79)
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L10
	} else {
		goto L35
	}
L33:
	;
	v95 = v71
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 40, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 8))) = v95 & int64(9223372036854775807)
	v103 = v78
	goto L28
L35:
	;
	if v80 == int32(0) {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	v94 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 24, 8)))
	v95 = v94
	goto L34
L37:
	;
	F_dlfree(m, v80)
	mBase = m.M
	goto L36
L38:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v85 == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v89 = F_malloc_usable_size(m, v80)
	mBase = m.M
	v92 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v89))
	goto L37
L40:
	;
	if v129 != v16 {
		v63 = v129
		v69 = v103
		goto L24
	} else {
		goto L50
	}
L41:
	;
	v108 = v105
	goto L44
L42:
	;
	goto L43
L43:
	;
	v117 = v63
	goto L47
L44:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v115 != 0 {
		v108 = v115
		goto L44
	} else {
		goto L46
	}
L46:
	;
	v129 = v108
	goto L40
L47:
	;
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 8, 4)))
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 4)))
	if v117 != v126 {
		v117 = v125
		goto L47
	} else {
		goto L49
	}
L48:
	;
	v129 = v125
	goto L40
L49:
	;
	goto L48
L50:
	;
	goto L25
L51:
	;
	v202 = v34
	goto L1
L52:
	;
	if v177 != v16 {
		v19 = v177
		goto L5
	} else {
		goto L62
	}
L53:
	;
	v156 = v153
	goto L56
L54:
	;
	goto L55
L55:
	;
	v165 = v19
	goto L59
L56:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 4)))
	if v163 != 0 {
		v156 = v163
		goto L56
	} else {
		goto L58
	}
L58:
	;
	v177 = v156
	goto L52
L59:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 8, 4)))
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 0, 4)))
	if v165 != v174 {
		v165 = v173
		goto L59
	} else {
		goto L61
	}
L60:
	;
	v177 = v173
	goto L52
L61:
	;
	goto L60
L62:
	;
	goto L6
}
