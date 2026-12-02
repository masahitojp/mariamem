package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZN23ha_innobase_inplace_ctxD0Ev(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F__ZN23ha_innobase_inplace_ctxD2Ev(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F__ZN23ha_innodb_binlog_reader14data_availableEv(m *base.Module, l0 int32) int32 {
	var __spinGuard uint32
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v39 int64
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4)))
	if v4 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v61 = int32(1)
	goto L3
L2:
	;
	v6 = l0 + int32(40)
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 34, 1))))
	if v11 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	return v61
L4:
	;
	v61 = v60
	goto L3
L5:
	;
	v60 = int32(1)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v15 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if v15 != int64(-1) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v20 = v15
	goto L11
L9:
	;
	v54 = int32(0)
	goto L10
L10:
	;
	v60 = v54
	goto L4
L11:
	;
	__spinGuard++
	if __spinGuard&16383 == 0 {
		base.SpinRelax()
	}
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 8)))
	if base.Ui64(v23+int64(1)) < base.Ui64(v20) {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 20, 4)))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 16, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737088, 0, 4)))
	v54 = base.B2i32(base.Ui64(base.I64_extend_i32_u(v41|v42<<(uint(v44)%32))) < base.Ui64(v36))
	goto L10
L13:
	;
	v60 = int32(1)
	goto L4
L14:
	;
	goto L15
L15:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 76, 4)))
	v30 = int32(3)
	v35 = int32(0)
	v36 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v28+base.I32_wrap_i64(v23)&v30<<(uint(v30)%32), int32(0), 8)))))
	v39 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	if v39 != v20 {
		v20 = v39
		goto L11
	} else {
		goto L16
	}
L16:
	;
	goto L12
}
func F__ZN23ha_innodb_binlog_readerC2Ebyy(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v33 int64
	_ = v33
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v38 int32
	_ = v38
	var v51 int32
	_ = v51
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int64
	_ = v73
	var v75 int64
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v102 int32
	_ = v102
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	v8 = m.G0
	v9 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v9
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16873732)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v9
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = int64(0)
	v19 = F_my_malloc(m, int32(32768), int32(0))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16873400)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v19
		v27 = l0 + int32(40)
		if l1 != 0 {
			v30 = int32(27587360)
		} else {
			v30 = int32(27587392)
		}
		v31 = int64(-1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8))) = v31
		v33 = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v33
		v35, v35__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v27, int32(16), v35, v35__h)
		v38 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 84, 1))) = uint8(v38)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 80, 4))) = int32(-1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 76, 4))) = v30
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 4))) = v38
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 64, 8))) = v33
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8))) = v31
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 34, 1))) = uint8(v38)
		v51 = int32(255)
		*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 32, 2))) = uint16(v51)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1348, 4))) = int32(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1340, 8))) = int64(0)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1328, 8))) = int64(-1)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 8))) = int64(34359738368)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = l0 + int32(144)
		v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4)))
		v66 = F___wrap_malloc(m, v65)
		mBase = m.M
		v67 = m.ExcPending
		if v67 != 0 {
			v102 = int32(m.ExcTag)
			v103 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			v106 = F__ZN21handler_binlog_readerD2Ev(m, l0)
			mBase = m.M
			v107 = m.ExcPending
			if v107 != 0 {
			} else {
				{
					m.ExcTag = uint32(v102)
					m.ExcVals[0] = uint64(v103)
					m.ExcPending = 1
				}
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v66
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1336, 4))) = v66
			v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18737092, 0, 4))))
			if base.Ui64(v73) < base.Ui64(l3) {
				v75 = l3
			} else {
				v75 = v73
			}
			F__ZN19binlog_chunk_reader4seekEyy(m, v27, l2, v75)
			mBase = m.M
			v77 = m.ExcPending
			if v77 != 0 {
				v78 = int32(m.ExcTag)
				v79 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(128))), 0, 4)))
				if v82 != l0+int32(144) {
					v86 = m.G0
					F_my_free(m, v82)
					mBase = m.M
					v88 = m.ExcPending
					if v88 != 0 {
						m.ExcPending = 0
						m.G0 = v86
						F__ZSt9terminatev(m)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							v102 = int32(m.ExcTag)
							v103 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							v106 = F__ZN21handler_binlog_readerD2Ev(m, l0)
							mBase = m.M
							v107 = m.ExcPending
							if v107 != 0 {
							} else {
								{
									m.ExcTag = uint32(v102)
									m.ExcVals[0] = uint64(v103)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						F__ZN19binlog_chunk_readerD2Ev(m, v27)
						mBase = m.M
						v97 = m.ExcPending
						if v97 != 0 {
						} else {
							{
								m.ExcTag = uint32(v78)
								m.ExcVals[0] = uint64(v79)
								m.ExcPending = 1
							}
						}
						v102 = int32(m.ExcTag)
						v103 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v8
						v106 = F__ZN21handler_binlog_readerD2Ev(m, l0)
						mBase = m.M
						v107 = m.ExcPending
						if v107 != 0 {
						} else {
							{
								m.ExcTag = uint32(v102)
								m.ExcVals[0] = uint64(v103)
								m.ExcPending = 1
							}
						}
						return int32(0)
					}
				} else {
					F__ZN19binlog_chunk_readerD2Ev(m, v27)
					mBase = m.M
					v97 = m.ExcPending
					if v97 != 0 {
					} else {
						{
							m.ExcTag = uint32(v78)
							m.ExcVals[0] = uint64(v79)
							m.ExcPending = 1
						}
					}
					v102 = int32(m.ExcTag)
					v103 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					v106 = F__ZN21handler_binlog_readerD2Ev(m, l0)
					mBase = m.M
					v107 = m.ExcPending
					if v107 != 0 {
					} else {
						{
							m.ExcTag = uint32(v102)
							m.ExcVals[0] = uint64(v103)
							m.ExcPending = 1
						}
					}
					return int32(0)
				}
			} else {
				v109 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 1))) = uint8(v109)
				return l0
			}
		}
	}
}
func F__ZN23ha_seq_group_by_handler9init_scanEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v2)
	return int32(0)
}
