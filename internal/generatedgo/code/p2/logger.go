package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_logger_open(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v97 int64
	_ = v97
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int64
	_ = v126
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	v5 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(736)
	m.G0 = v10
	if base.Ui32(int32(999)) < base.Ui32(l2) {
		v143 = v5
		m.G0 = v10 + int32(736)
		return v143
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 688, 4))) = l2
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 680, 8))) = l1
		v17 = v10 + int32(168)
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18129028, 0, 4)))
		v22 = F_fn_format(m, v17, l0, v19, int32(8953159), int32(4))
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			v26 = F_strlen(m, v22)
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 692, 4))) = v26
			if l2 == int32(0) {
				v38 = v5
			} else {
				if base.Ui32(l2) < base.Ui32(int32(10)) {
					v38 = int32(1)
				} else {
					if base.Ui32(l2) < base.Ui32(int32(100)) {
						v37 = int32(2)
					} else {
						v37 = int32(3)
					}
					v38 = v37
				}
			}
			if base.Ui32(v26+v38-int32(512)) <= base.Ui32(int32(-514)) {
				v44 = m.G1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4))) = int32(37)
				v143 = int32(0)
				m.G0 = v10 + int32(736)
				return v143
			} else {
				v48 = int32(0)
				v51 = F_my_open(m, v17, int32(268439553), v48)
				mBase = m.M
				v52 = m.ExcPending
				if v52 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v51
					if v51 < int32(0) {
						v56 = m.G1
						v57 = m.G1
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57+int32(368))), 0, 4)))
						v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v61
						v143 = v48
						m.G0 = v10 + int32(736)
						return v143
					} else {
						v65 = F_my_malloc(m, int32(736), int32(0))
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							if v65 == int32(0) {
								v69 = int32(0)
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								v72 = F_my_close(m, v70, v69)
								mBase = m.M
								v73 = m.ExcPending
								if v73 != 0 {
									return int32(0)
								} else {
									v143 = v69
									m.G0 = v10 + int32(736)
									return v143
								}
							} else {
								base.MemoryCopy(m, v65, v10, int32(736))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 724, 4))) = int32(0)
								v84 = m.G0
								v86 = v84 - int32(32)
								v88 = v86 + int32(16)
								v89 = int64(0)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8))) = v89
								v92 = v86 + int32(24)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8))) = v89
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8))) = v89
								v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v86)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(700))), 0, 8))) = v97
								v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(708))), 0, 8))) = v101
								v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(716))), 0, 8))) = v105
								if base.Ui32(l3-int32(1)) < base.Ui32(int32(1023)) {
									v116 = int32(1024)
								} else {
									v116 = l3
								}
								if base.Ui64(l1) < base.Ui64(base.I64_extend_i32_u(v116)) {
									v119 = base.I32_wrap_i64(l1)
								} else {
									v119 = v116
								}
								if l2 != 0 {
									v120 = v119
								} else {
									v120 = v116
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 696, 4))) = v120
								v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								v126 = F_my_seek(m, v122, int64(0), int32(2), int32(0))
								mBase = m.M
								v127 = m.ExcPending
								if v127 != 0 {
									return int32(0)
								} else {
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 728, 8))) = v126
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 696, 4)))
									if v129 == int32(0) {
										v143 = v65
										m.G0 = v10 + int32(736)
										return v143
									} else {
										v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
										v138 = F_init_io_cache_ext(m, v65+int32(8), v134, v129, int32(2), v126, int32(0), int32(20))
										mBase = m.M
										v139 = m.ExcPending
										if v139 != 0 {
											return int32(0)
										} else {
											v143 = v65
											m.G0 = v10 + int32(736)
											return v143
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_logger_set_filesize_limit(m *base.Module, l0 int32, l1 int64) int32 {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 680, 8))) = l1
	return int32(0)
}
