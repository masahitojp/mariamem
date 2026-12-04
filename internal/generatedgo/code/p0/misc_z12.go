package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z12dtuple_printP8_IO_FILEPK8dtuple_t(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v138 int64
	_ = v138
	var v141 int32
	_ = v141
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int64
	_ = v161
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v173 int32
	_ = v173
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	v16 = m.G0
	v18 = v16 - int32(192)
	m.G0 = v18
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = v20
	v25 = F_fprintf(m, l0, int32(8940322), v18+int32(32))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	if v20 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857416, 0, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16857428, 0, 4)))
	v45 = int32(4)
	v47 = int32(0)
	goto L6
L4:
	;
	goto L5
L5:
	;
	m.G0 = v18 + int32(192)
	return
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = v47
	v59 = F_fprintf(m, l0, int32(8808281), v18+int32(16))
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L8
	}
L7:
	;
	goto L5
L8:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v62 = v61 + v45
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62+int32(4))), 0, 4)))
	if v65 != int32(-1) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	F_fputc(m, int32(59), l0)
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L1
	} else {
		goto L50
	}
L10:
	;
	v105 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 0, 1))))
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 51, 1))))
	if v109 < int32(0) {
		goto L27
	} else {
		goto L28
	}
L11:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62-int32(4))), 0, 4)))
	v71 = int32(1000)
	if base.Ui32(v71) <= base.Ui32(v65) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v103 = F_fwrite(m, int32(8759963), int32(9), int32(1), l0)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L1
	} else {
		goto L26
	}
L14:
	;
	v74 = v71
	goto L16
L15:
	;
	v74 = v65
	goto L16
L16:
	;
	F__Z12ut_print_bufP8_IO_FILEPKvm(m, l0, v70, v74)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L1
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v65) < base.Ui32(int32(1001)) {
		goto L9
	} else {
		goto L18
	}
L18:
	;
	v81 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v18+int32(52))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L19
	}
L19:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 8))) = base.I64_extend_i32_u(v65)
	goto L20
L20:
	;
	F__ZN2iblsERNSt3__213basic_ostreamIcNS0_11char_traitsIcEEEERKNS_9bytes_iecE(m, v81, v18+int32(40))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v93 = int32(m.ExcTag)
	v94 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v97 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEED1Ev(m, v81)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L25
	}
L23:
	;
	F__ZNKSt3__215basic_stringbufIcNS_11char_traitsIcEENS_9allocatorIcEEE3strEv(m, v18+int32(40), v18+int32(56))
	mBase = m.M
	v92 = m.ExcPending
	if v92 != 0 {
		goto L22
	} else {
		goto L24
	}
L24:
	;
	goto L10
L25:
	;
	{
		m.ExcTag = uint32(v93)
		m.ExcVals[0] = uint64(v94)
		m.ExcPending = 1
	}
	goto L1
L26:
	;
	goto L9
L27:
	;
	v112 = v106
	goto L29
L28:
	;
	v112 = v18 + int32(40)
	goto L29
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v112
	if v105&int32(1) != 0 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v118 = int32(8578514)
	goto L32
L31:
	;
	v118 = int32(8953159)
	goto L32
L32:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v118
	v121 = F_fprintf(m, l0, int32(8874515), v18)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L33
	}
L33:
	;
	v123 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 51, 1))))
	if v123 < int32(0) {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4)))
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4)))
	if v127 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L35:
	;
	goto L36
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v28
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28-int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81+v141)), 0, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = int32(16856140)
	v146 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 99, 1))))
	if v146 < int32(0) {
		goto L41
	} else {
		goto L42
	}
L37:
	;
	goto L36
L38:
	;
	F_dlfree(m, v127)
	mBase = m.M
	goto L37
L39:
	;
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v131 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v135 = F_malloc_usable_size(m, v127)
	mBase = m.M
	v138 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v135))
	goto L38
L41:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4)))
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4)))
	if v150 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L42:
	;
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = int32(16855732)
	v165 = F__ZNSt3__26localeD1Ev(m, v18+int32(60))
	mBase = m.M
	v166 = m.ExcPending
	if v166 != 0 {
		goto L1
	} else {
		goto L48
	}
L44:
	;
	goto L43
L45:
	;
	F_dlfree(m, v150)
	mBase = m.M
	goto L44
L46:
	;
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v154 == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	v158 = F_malloc_usable_size(m, v150)
	mBase = m.M
	v161 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v158))
	goto L45
L48:
	;
	v167 = F__ZNSt3__28ios_baseD2Ev(m, v18+int32(108))
	mBase = m.M
	v168 = m.ExcPending
	if v168 != 0 {
		goto L1
	} else {
		goto L49
	}
L49:
	;
	goto L9
L50:
	;
	F_fputc(m, int32(10), l0)
	mBase = m.M
	v176 = m.ExcPending
	if v176 != 0 {
		goto L1
	} else {
		goto L51
	}
L51:
	;
	v180 = v47 + int32(1)
	if v20 != v180 {
		v45 = v45 + int32(20)
		v47 = v180
		goto L6
	} else {
		goto L52
	}
L52:
	;
	goto L7
}
func F__Z12find_sys_varP3THDPKcmbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	v5 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	v14 = int32(27406960)
	v15 = F___pthread_mutex_lock(m, v14)
	mBase = m.M
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v16 + int32(1)
	v20 = F___pthread_mutex_unlock(m, v14)
	mBase = m.M
	if l2 != 0 {
		v23 = l2
	} else {
		v22 = F_strlen(m, l1)
		mBase = m.M
		v23 = v22
	}
	v24 = F_my_hash_search(m, int32(27473164), l1, v23)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		if v24 == int32(0) {
			v69 = v5
			v72 = int32(27406960)
			v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
			if v74 != 0 {
				v75 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v75)
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
				if v77 != 0 {
					v89 = F_pthread_cond_signal(m, int32(27406984))
					mBase = m.M
				} else {
				}
			} else {
				v78 = F___pthread_mutex_lock(m, v72)
				mBase = m.M
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
				v81 = v79 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v81
				if v81 != 0 {
				} else {
					v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
					if v83 == int32(0) {
					} else {
						v89 = F_pthread_cond_signal(m, int32(27406984))
						mBase = m.M
					}
				}
			}
			v91 = F___pthread_mutex_unlock(m, v72)
			mBase = m.M
			if l3 != 0 {
				m.G0 = v12 + int32(16)
				return v69
			} else {
				if v69 != 0 {
					m.G0 = v12 + int32(16)
					return v69
				} else {
					if l2 == int32(0) {
						v94 = F_strlen(m, l1)
						mBase = m.M
						v95 = v94
					} else {
						v95 = l2
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v95
					F_my_error(m, int32(1193), int32(0), v12)
					mBase = m.M
					v101 = m.ExcPending
					if v101 != 0 {
						return int32(0)
					} else {
						m.G0 = v12 + int32(16)
						return v69
					}
				}
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 12, 4)))
			v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, v24)
			mBase = m.M
			v33 = m.ExcPending
			if v33 != 0 {
				return int32(0)
			} else {
				if v32 == int32(0) {
					v69 = v24
					v72 = int32(27406960)
					v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
					if v74 != 0 {
						v75 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v75)
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
						if v77 != 0 {
							v89 = F_pthread_cond_signal(m, int32(27406984))
							mBase = m.M
						} else {
						}
					} else {
						v78 = F___pthread_mutex_lock(m, v72)
						mBase = m.M
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
						v81 = v79 - int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v81
						if v81 != 0 {
						} else {
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
							if v83 == int32(0) {
							} else {
								v89 = F_pthread_cond_signal(m, int32(27406984))
								mBase = m.M
							}
						}
					}
					v91 = F___pthread_mutex_unlock(m, v72)
					mBase = m.M
					if l3 != 0 {
						m.G0 = v12 + int32(16)
						return v69
					} else {
						if v69 != 0 {
							m.G0 = v12 + int32(16)
							return v69
						} else {
							if l2 == int32(0) {
								v94 = F_strlen(m, l1)
								mBase = m.M
								v95 = v94
							} else {
								v95 = l2
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v95
							F_my_error(m, int32(1193), int32(0), v12)
							mBase = m.M
							v101 = m.ExcPending
							if v101 != 0 {
								return int32(0)
							} else {
								m.G0 = v12 + int32(16)
								return v69
							}
						}
					}
				} else {
					v37 = F___pthread_mutex_lock(m, int32(27478212))
					mBase = m.M
					if l0 != 0 {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
						v39 = v38
					} else {
						v39 = v5
					}
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 128, 4)))
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 24, 1))))
					if v41&int32(8) != 0 {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 4)))
						if v44 == int32(0) {
							v61 = v40
							if v61 != 0 {
								v63 = v24
							} else {
								v63 = int32(0)
							}
							v65 = v63
							v67 = F___pthread_mutex_unlock(m, int32(27478212))
							mBase = m.M
							v69 = v65
							v72 = int32(27406960)
							v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
							if v74 != 0 {
								v75 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v75)
								v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
								if v77 != 0 {
									v89 = F_pthread_cond_signal(m, int32(27406984))
									mBase = m.M
								} else {
								}
							} else {
								v78 = F___pthread_mutex_lock(m, v72)
								mBase = m.M
								v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
								v81 = v79 - int32(1)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v81
								if v81 != 0 {
								} else {
									v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
									if v83 == int32(0) {
									} else {
										v89 = F_pthread_cond_signal(m, int32(27406984))
										mBase = m.M
									}
								}
							}
							v91 = F___pthread_mutex_unlock(m, v72)
							mBase = m.M
							if l3 != 0 {
								m.G0 = v12 + int32(16)
								return v69
							} else {
								if v69 != 0 {
									m.G0 = v12 + int32(16)
									return v69
								} else {
									if l2 == int32(0) {
										v94 = F_strlen(m, l1)
										mBase = m.M
										v95 = v94
									} else {
										v95 = l2
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v95
									F_my_error(m, int32(1193), int32(0), v12)
									mBase = m.M
									v101 = m.ExcPending
									if v101 != 0 {
										return int32(0)
									} else {
										m.G0 = v12 + int32(16)
										return v69
									}
								}
							}
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 28, 4))) = v47 + int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v40
							if v39 == int32(0) {
								v61 = v40
								if v61 != 0 {
									v63 = v24
								} else {
									v63 = int32(0)
								}
								v65 = v63
								v67 = F___pthread_mutex_unlock(m, int32(27478212))
								mBase = m.M
								v69 = v65
								v72 = int32(27406960)
								v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
								if v74 != 0 {
									v75 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v75)
									v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
									if v77 != 0 {
										v89 = F_pthread_cond_signal(m, int32(27406984))
										mBase = m.M
									} else {
									}
								} else {
									v78 = F___pthread_mutex_lock(m, v72)
									mBase = m.M
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
									v81 = v79 - int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v81
									if v81 != 0 {
									} else {
										v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v83 == int32(0) {
										} else {
											v89 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										}
									}
								}
								v91 = F___pthread_mutex_unlock(m, v72)
								mBase = m.M
								if l3 != 0 {
									m.G0 = v12 + int32(16)
									return v69
								} else {
									if v69 != 0 {
										m.G0 = v12 + int32(16)
										return v69
									} else {
										if l2 == int32(0) {
											v94 = F_strlen(m, l1)
											mBase = m.M
											v95 = v94
										} else {
											v95 = l2
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v95
										F_my_error(m, int32(1193), int32(0), v12)
										mBase = m.M
										v101 = m.ExcPending
										if v101 != 0 {
											return int32(0)
										} else {
											m.G0 = v12 + int32(16)
											return v69
										}
									}
								}
							} else {
								v58 = F_insert_dynamic(m, v39+int32(2428), v12+int32(12))
								mBase = m.M
								v59 = m.ExcPending
								if v59 != 0 {
									return int32(0)
								} else {
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									v61 = v60
									if v61 != 0 {
										v63 = v24
									} else {
										v63 = int32(0)
									}
									v65 = v63
									v67 = F___pthread_mutex_unlock(m, int32(27478212))
									mBase = m.M
									v69 = v65
									v72 = int32(27406960)
									v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
									if v74 != 0 {
										v75 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v75)
										v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
										if v77 != 0 {
											v89 = F_pthread_cond_signal(m, int32(27406984))
											mBase = m.M
										} else {
										}
									} else {
										v78 = F___pthread_mutex_lock(m, v72)
										mBase = m.M
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
										v81 = v79 - int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v81
										if v81 != 0 {
										} else {
											v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
											if v83 == int32(0) {
											} else {
												v89 = F_pthread_cond_signal(m, int32(27406984))
												mBase = m.M
											}
										}
									}
									v91 = F___pthread_mutex_unlock(m, v72)
									mBase = m.M
									if l3 != 0 {
										m.G0 = v12 + int32(16)
										return v69
									} else {
										if v69 != 0 {
											m.G0 = v12 + int32(16)
											return v69
										} else {
											if l2 == int32(0) {
												v94 = F_strlen(m, l1)
												mBase = m.M
												v95 = v94
											} else {
												v95 = l2
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v95
											F_my_error(m, int32(1193), int32(0), v12)
											mBase = m.M
											v101 = m.ExcPending
											if v101 != 0 {
												return int32(0)
											} else {
												m.G0 = v12 + int32(16)
												return v69
											}
										}
									}
								}
							}
						}
					} else {
						v65 = v5
						v67 = F___pthread_mutex_unlock(m, int32(27478212))
						mBase = m.M
						v69 = v65
						v72 = int32(27406960)
						v74 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))))
						if v74 != 0 {
							v75 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 80, 1))) = uint8(v75)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
							if v77 != 0 {
								v89 = F_pthread_cond_signal(m, int32(27406984))
								mBase = m.M
							} else {
							}
						} else {
							v78 = F___pthread_mutex_lock(m, v72)
							mBase = m.M
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4)))
							v81 = v79 - int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 72, 4))) = v81
							if v81 != 0 {
							} else {
								v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406960, 76, 4)))
								if v83 == int32(0) {
								} else {
									v89 = F_pthread_cond_signal(m, int32(27406984))
									mBase = m.M
								}
							}
						}
						v91 = F___pthread_mutex_unlock(m, v72)
						mBase = m.M
						if l3 != 0 {
							m.G0 = v12 + int32(16)
							return v69
						} else {
							if v69 != 0 {
								m.G0 = v12 + int32(16)
								return v69
							} else {
								if l2 == int32(0) {
									v94 = F_strlen(m, l1)
									mBase = m.M
									v95 = v94
								} else {
									v95 = l2
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = l1
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v95
								F_my_error(m, int32(1193), int32(0), v12)
								mBase = m.M
								v101 = m.ExcPending
								if v101 != 0 {
									return int32(0)
								} else {
									m.G0 = v12 + int32(16)
									return v69
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__Z12mhnsw_insertP5TABLEP6st_key(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v148 int32
	_ = v148
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v191 int32
	_ = v191
	var v196, v196__h uint64
	_, _ = v196, v196__h
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v235 int32
	_ = v235
	var v238 float64
	_ = v238
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v243 float64
	_ = v243
	var v244 float64
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v270 int32
	_ = v270
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v280 int32
	_ = v280
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v312 int32
	_ = v312
	var v319, v319__h uint64
	_, _ = v319, v319__h
	var v325 int32
	_ = v325
	var v326 float64
	_ = v326
	var v327 int64
	_ = v327
	var v328 int32
	_ = v328
	var v329 float32
	_ = v329
	var v330 float64
	_ = v330
	var v331 int32
	_ = v331
	var v339 int32
	_ = v339
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v359 int32
	_ = v359
	var v363 int32
	_ = v363
	var v382 int32
	_ = v382
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v425 int32
	_ = v425
	var v426 int32
	_ = v426
	var v427 int32
	_ = v427
	var v429 int32
	_ = v429
	var v431 int32
	_ = v431
	var v432 int32
	_ = v432
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v447 int32
	_ = v447
	var v450 float32
	_ = v450
	var v451 float32
	_ = v451
	var v453 float32
	_ = v453
	var v455 float64
	_ = v455
	var v456 float64
	_ = v456
	var v458 float64
	_ = v458
	var v460 int64
	_ = v460
	var v463 float64
	_ = v463
	var v464 int64
	_ = v464
	var v465 int64
	_ = v465
	var v467 float64
	_ = v467
	var v468 float64
	_ = v468
	var v470 float64
	_ = v470
	var v471 float64
	_ = v471
	var v475 float64
	_ = v475
	var v488 int32
	_ = v488
	var v496 int32
	_ = v496
	var v510 int32
	_ = v510
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v547 int32
	_ = v547
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v556 int32
	_ = v556
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v568 int32
	_ = v568
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v581 int32
	_ = v581
	var v614 int32
	_ = v614
	var v615 int64
	_ = v615
	var v618 int32
	_ = v618
	var v619 int32
	_ = v619
	var v623 int32
	_ = v623
	var v624 int32
	_ = v624
	var v625 int32
	_ = v625
	var v626 int32
	_ = v626
	var v632 int32
	_ = v632
	var v652 int32
	_ = v652
	var v653 int64
	_ = v653
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v669 int32
	_ = v669
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v680 int32
	_ = v680
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v692 int32
	_ = v692
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v701 int32
	_ = v701
	var v702 int32
	_ = v702
	var v727 int32
	_ = v727
	var v728 int64
	_ = v728
	var v734 int32
	_ = v734
	var v754 int32
	_ = v754
	var v755 int64
	_ = v755
	var v758 int32
	_ = v758
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v793 int32
	_ = v793
	var v794 int32
	_ = v794
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v800 int32
	_ = v800
	var v801 int32
	_ = v801
	var v807 int32
	_ = v807
	var v811 int32
	_ = v811
	var v826 int32
	_ = v826
	var v830 int32
	_ = v830
	var v834 int32
	_ = v834
	var v835 int32
	_ = v835
	var v838 int32
	_ = v838
	var v840 int32
	_ = v840
	var v844 int32
	_ = v844
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v859 int32
	_ = v859
	var v861 int32
	_ = v861
	var v864 int32
	_ = v864
	var v866 int32
	_ = v866
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v879 int32
	_ = v879
	var v896 int32
	_ = v896
	var v899 int64
	_ = v899
	var v904 int32
	_ = v904
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v918 int32
	_ = v918
	var v920 int32
	_ = v920
	var v922 int32
	_ = v922
	var v928 int32
	_ = v928
	v3 = int32(0)
	v19 = m.G0
	v21 = v19 - int32(176)
	m.G0 = v21
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 152, 4))) = int32(18521900)
	v29, v29__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(156), v29, v29__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 2))) = uint16(v3)
	goto L4
L1:
	;
	goto L186
L2:
	;
	v826 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))))
	if v826 != int32(1) {
		v879 = v811
		goto L1
	} else {
		goto L166
	}
L3:
	;
	v793 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v794 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 352, 4))) = v794
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 404, 4))) = v794
	goto L161
L4:
	;
	v35 = v21 + int32(152)
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 132, 4)))
	v40 = m.T0[v39].(func(*base.Module, int32, int32, int32) int32)(m, v26, v35, v35)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v754 = int32(m.ExcTag)
	v755 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v758 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 1))))
	if v758 == int32(1) {
		goto L152
	} else {
		goto L153
	}
L7:
	;
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 316, 4)))
	m.T0[v47].(func(*base.Module, int32, int32))(m, v44, v45)
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v53 = F__ZN11MHNSW_Share7acquireEPPS_P5TABLEb(m, v21+int32(148), l0, int32(1))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L9
	}
L9:
	;
	v55 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 144, 1))) = uint8(v55)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 140, 4))) = l0
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 136, 4))) = v58
	goto L10
L10:
	;
	if v53 != 0 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	v727 = int32(m.ExcTag)
	v728 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	F__ZN6detail10scope_exitIZ12mhnsw_insertP5TABLEP6st_keyE3_x24_0ED2Ev(m, v21+int32(136))
	mBase = m.M
	v734 = m.ExcPending
	if v734 != 0 {
		goto L6
	} else {
		goto L151
	}
L13:
	;
	if v53 != int32(137) {
		v879 = v53
		goto L1
	} else {
		goto L16
	}
L14:
	;
	goto L15
L15:
	;
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 464, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	if v160 != v161 {
		goto L30
	} else {
		goto L31
	}
L16:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 464, 4))) = v62
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 488, 1))) = uint8(base.B2i32(base.Ui32(int32(1535)) < base.Ui32(v62)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 460, 4))) = int32(base.Ui32(v62) >> (uint(int32(2)) % 32))
	v71 = v58 + int32(4)
	v72 = F___pthread_mutex_lock(m, v71)
	mBase = m.M
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 460, 4)))
	v84 = F_alloc_root(m, v58+int32(260), v75+v76+v78<<(uint(int32(1))%32)+int32(26))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v86 = F___pthread_mutex_unlock(m, v71)
	mBase = m.M
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 124, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))) = v58
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 13, 1))))
	v97 = v95 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 13, 1))) = uint8(v97)
	v100 = v84 + int32(14)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	if v101 != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	base.MemoryFill(m, v100, int32(255), v101)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4)))
	if v104 != 0 {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	base.MemoryCopy(m, v100+v105, v90, v104)
	goto L23
L22:
	;
	goto L23
L23:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4)))
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	v112 = F__ZN7FVector6createEPK11MHNSW_SharePvPKv(m, v58, v108+(v100+v109), v91)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 4, 4))) = v112
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	if v114 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v156 = F__ZN11FVectorNode4saveEP5TABLE(m, v84, v23)
	mBase = m.M
	v157 = m.ExcPending
	if v157 != 0 {
		goto L12
	} else {
		goto L28
	}
L25:
	;
	v115 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 12, 1))) = uint8(v115)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v119 = v117 + int32(4)
	v120 = F___pthread_mutex_lock(m, v119)
	mBase = m.M
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 480, 4)))
	v132 = F_alloc_root(m, v117+int32(260), (v123<<(uint(int32(3))%32)+int32(24))&int32(-32)|int32(8))
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L12
	} else {
		goto L26
	}
L26:
	;
	v134 = F___pthread_mutex_unlock(m, v119)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4))) = v132
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 480, 4)))
	v139 = v132 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = v139
	v141 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = v141
	v148 = (v137<<(uint(int32(3))%32) + int32(24)) & int32(-32)
	if v148 == v141 {
		goto L24
	} else {
		goto L27
	}
L27:
	;
	base.MemoryFill(m, v139, int32(0), v148)
	goto L24
L28:
	;
	if v156 != 0 {
		v879 = v156
		goto L1
	} else {
		goto L29
	}
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 468, 4))) = v84
	v879 = int32(0)
	goto L1
L30:
	;
	v163 = m.G1
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163+int32(368))), 0, 4)))
	goto L33
L31:
	;
	goto L32
L32:
	;
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v172 = v21 + int32(120)
	v177 = v170
	goto L35
L33:
	;
	v167 = int32(126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v167
	v879 = v167
	goto L1
L34:
	;
	base.Simd_p_fx174(m, v21)
	v199 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 112, 1))) = uint8(v199)
	goto L41
L35:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4)))
	if v179 != 0 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 4, 4))) = v179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 0, 4))) = v170
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 8, 4))) = v187
	v189 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 24, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v172)), 12, 2))) = uint16(v189)
	v191 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 0, 4))) = v191
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 4, 4))) = v191
	goto L34
L37:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 4, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	if base.Ui32(v181-int32(16)) <= base.Ui32(v180) {
		v177 = v179
		goto L35
	} else {
		goto L40
	}
L38:
	;
	goto L39
L39:
	;
	goto L36
L40:
	;
	goto L39
L41:
	;
	v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 20, 4)))
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 480, 4)))
	v206 = v202<<(uint(int32(3))%32) + int32(28)
	v207 = F_alloc_root(m, v201, v206)
	mBase = m.M
	v208 = m.ExcPending
	if v208 != 0 {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v652 = int32(m.ExcTag)
	v653 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v657 = v21 + int32(96)
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 16, 1))))
	if v658 == int32(1) {
		goto L129
	} else {
		goto L130
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 88, 4))) = v207
	v211 = v206 & int32(-32)
	if v211 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	base.MemoryFill(m, v207, int32(0), v211)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 468, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = v214
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 92, 4))) = int32(1)
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 480, 4)))
	v220 = v24 + int32(1776)
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4)))
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 8, 4)))
	v230 = base.I32_rem_u_s(v224+v225*int32(3), v229)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 0, 4))) = v230
	v235 = base.I32_rem_u_s(v230+v224+int32(33), v229)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 4, 4))) = v235
	v238 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v220)), 16, 8)))
	goto L48
L48:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4)))
	v241 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 1))))
	goto L49
L49:
	;
	v243 = F_log(m, base.F64_convert_i32_u(v218))
	mBase = m.M
	v244 = F_log(m, base.F64_div(base.F64_convert_i32_u(v230), v238))
	mBase = m.M
	goto L50
L50:
	;
	v246 = v58 + int32(4)
	v247 = F___pthread_mutex_lock(m, v246)
	mBase = m.M
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4)))
	v253 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 460, 4)))
	v259 = F_alloc_root(m, v58+int32(260), v250+v251+v253<<(uint(int32(1))%32)+int32(26))
	mBase = m.M
	v260 = m.ExcPending
	if v260 != 0 {
		goto L43
	} else {
		goto L52
	}
L52:
	;
	v261 = F___pthread_mutex_unlock(m, v246)
	mBase = m.M
	v265 = (v241 + int32(1)) & int32(255)
	v270 = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_mul(base.F64_div(float64(-1), v243), v244)))
	v274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274)), 124, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 0, 4))) = v58
	v280 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 13, 1))))
	v282 = v280 & int32(252)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 13, 1))) = uint8(v282)
	v285 = v259 + int32(14)
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	if v286 != 0 {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	base.MemoryFill(m, v285, int32(255), v286)
	goto L55
L54:
	;
	goto L55
L55:
	;
	if base.Ui32(v265) < base.Ui32(v270) {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v289 = v265
	goto L58
L57:
	;
	v289 = v270
	goto L58
L58:
	;
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4)))
	if v290 != 0 {
		goto L59
	} else {
		goto L60
	}
L59:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	base.MemoryCopy(m, v285+v291, v275, v290)
	goto L61
L60:
	;
	goto L61
L61:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 472, 4)))
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 476, 4)))
	v298 = F__ZN7FVector6createEPK11MHNSW_SharePvPKv(m, v58, v294+(v285+v295), v276)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4))) = v298
	F__ZN11FVectorNode18alloc_neighborhoodEh(m, v259, v289)
	mBase = m.M
	v301 = m.ExcPending
	if v301 != 0 {
		goto L43
	} else {
		goto L62
	}
L62:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v304)), 640, 4)))
	v306 = m.T0[v305].(func(*base.Module, int32, int32) int32)(m, v302, int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L43
	} else {
		goto L63
	}
L63:
	;
	v308 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 352, 4))) = v308
	if v306 != 0 {
		goto L64
	} else {
		goto L65
	}
L64:
	;
	v312 = v308
	goto L66
L65:
	;
	v312 = int32(2)
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 404, 4))) = v312
	if v306 != 0 {
		v811 = v306
		goto L2
	} else {
		goto L67
	}
L67:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 32, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v241
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4))) = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v58
	v319, v319__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v21, int32(40), v319, v319__h)
	base.Simd_p_v128_store(m, v21, int32(56), v319, v319__h)
	goto L68
L68:
	;
	v325 = F___pthread_mutex_lock(m, v246)
	mBase = m.M
	v326 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 328, 8)))
	v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 312, 8)))
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 308, 4)))
	v329 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 304, 4)))
	v330 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 296, 8)))
	v331 = F___pthread_mutex_unlock(m, v246)
	mBase = m.M
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 24, 4))) = v329
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 16, 8))) = v330
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 80, 8))) = base.F64_div(base.F64_convert_i32_u(v328), float64(1.3))
	v339 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 488, 1))))
	if v339 != int32(1) {
		v353 = int32(0)
		goto L71
	} else {
		goto L72
	}
L70:
	;
	v614 = int32(m.ExcTag)
	v615 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v21
	v618 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
	v619 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 352, 4))) = v619
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 404, 4))) = v619
	goto L124
L71:
	;
	v355 = v21 + int32(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4))) = v353
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v363 = v359
	goto L77
L72:
	;
	if base.Ui64(v327) < base.Ui64(int64(10001)) {
		v353 = int32(1)
		goto L71
	} else {
		goto L73
	}
L73:
	;
	if base.F64_lt(base.F64_sqrt(base.F64_div(v326, base.F64_convert_i64_u(v327))), float64(0.05)) != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v352 = int32(2)
	goto L76
L75:
	;
	v352 = int32(0)
	goto L76
L76:
	;
	v353 = v352
	goto L71
L77:
	;
	if v363 <= v289 {
		goto L80
	} else {
		goto L81
	}
L78:
	;
	v431 = F__ZN11FVectorNode4saveEP5TABLE(m, v259, v23)
	mBase = m.M
	v432 = m.ExcPending
	if v432 != 0 {
		goto L70
	} else {
		goto L92
	}
L79:
	;
	goto L78
L80:
	;
	v382 = v363
	goto L83
L81:
	;
	goto L82
L82:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	v425 = F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m, v21, v419, float32(-1), int32(1), v21+int32(88), int32(0))
	mBase = m.M
	v426 = m.ExcPending
	if v426 != 0 {
		goto L70
	} else {
		goto L90
	}
L83:
	;
	if v382 < int32(0) {
		goto L79
	} else {
		goto L85
	}
L85:
	;
	v399 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 480, 4)))
	v404 = v401 << (uint(base.B2i32(v382 == int32(0))) % 32)
	v408 = F__ZL12search_layerP11MHNSW_paramPK7FVectorfjP12Neighborhoodb(m, v21, v399, float32(-1), v404, v21+int32(88), int32(1))
	mBase = m.M
	v409 = m.ExcPending
	if v409 != 0 {
		goto L70
	} else {
		goto L86
	}
L86:
	;
	if v408 != 0 {
		v778 = v408
		goto L3
	} else {
		goto L87
	}
L87:
	;
	v413 = F__ZL16select_neighborsP11MHNSW_paramP11FVectorNodeRK12NeighborhoodS2_m(m, v21, v259, v21+int32(88), int32(0), v404)
	mBase = m.M
	v414 = m.ExcPending
	if v414 != 0 {
		goto L70
	} else {
		goto L88
	}
L88:
	;
	if v413 != 0 {
		v778 = v413
		goto L3
	} else {
		goto L89
	}
L89:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v417 = v415 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v417
	v382 = v417
	goto L83
L90:
	;
	if v425 != 0 {
		v778 = v425
		goto L3
	} else {
		goto L91
	}
L91:
	;
	v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v429 = v427 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v429
	v363 = v429
	goto L77
L92:
	;
	if v431 != 0 {
		v778 = v431
		goto L3
	} else {
		goto L93
	}
L93:
	;
	v444 = v58 + int32(4)
	v445 = F___pthread_mutex_lock(m, v444)
	mBase = m.M
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 308, 4)))
	v447 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 308, 4))) = v446 + v447
	v450 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 8, 4)))
	v451 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 304, 4)))
	if base.F32_gt(v450, v451) != 0 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	if base.Ui32(v241) < base.Ui32(v289) {
		goto L104
	} else {
		goto L105
	}
L95:
	;
	v453 = v450
	goto L97
L96:
	;
	v453 = v451
	goto L97
L97:
	;
	*(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 304, 4))) = v453
	v455 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 8)))
	v456 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 296, 8)))
	if base.F64_gt(v455, v456) != 0 {
		goto L98
	} else {
		goto L99
	}
L98:
	;
	v458 = v455
	goto L100
L99:
	;
	v458 = v456
	goto L100
L100:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 296, 8))) = v458
	v460 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 16, 8)))
	if v460 != int64(0) {
		goto L101
	} else {
		goto L102
	}
L101:
	;
	v463 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 24, 8)))
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 312, 8)))
	v465 = v464 + v460
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 312, 8))) = v465
	v467 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 320, 8)))
	v468 = base.F64_sub(v463, v467)
	v470 = base.F64_div(v468, base.F64_convert_i64_u(v465))
	v471 = base.F64_convert_i64_u(v460)
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 320, 8))) = base.F64_add(base.F64_mul(v470, v471), v467)
	v475 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 328, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 328, 8))) = base.F64_add(v475, base.F64_mul(base.F64_mul(base.F64_mul(v468, v470), base.F64_convert_i64_u(v464)), v471))
	goto L103
L102:
	;
	goto L103
L103:
	;
	v488 = F___pthread_mutex_unlock(m, v444)
	mBase = m.M
	goto L94
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 468, 4))) = v259
	goto L106
L105:
	;
	goto L106
L106:
	;
	v496 = v289
	goto L107
L107:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4))) = v496
	v510 = int32(0)
	if v496 < v510 {
		v778 = v510
		goto L3
	} else {
		goto L109
	}
L109:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4)))
	v516 = v513 + v496<<(uint(int32(3))%32)
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v516)), 4, 4)))
	if v517 != 0 {
		goto L110
	} else {
		goto L111
	}
L110:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 480, 4)))
	v520 = int32(0)
	v522 = v519 << (uint(base.B2i32(v496 == v520)) % 32)
	v527 = v516
	v529 = v496
	v530 = v520
	goto L113
L111:
	;
	v581 = v496
	goto L112
L112:
	;
	v496 = v581 - int32(1)
	goto L107
L113:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527)), 0, 4)))
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v542+v530<<(uint(int32(2))%32))), 0, 4)))
	v547 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v546)), 8, 4)))
	v550 = v547 + v529<<(uint(int32(3))%32)
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 4, 4)))
	if base.Ui32(v551) < base.Ui32(v522) {
		goto L116
	} else {
		goto L117
	}
L114:
	;
	v581 = v570
	goto L112
L115:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	v565 = F__ZN11FVectorNode4saveEP5TABLE(m, v546, v564)
	mBase = m.M
	v566 = m.ExcPending
	if v566 != 0 {
		goto L70
	} else {
		goto L121
	}
L116:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 4, 4))) = v551 + int32(1)
	v556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556+v551<<(uint(int32(2))%32))), 0, 4))) = v259
	goto L115
L117:
	;
	goto L118
L118:
	;
	v561 = F__ZL16select_neighborsP11MHNSW_paramP11FVectorNodeRK12NeighborhoodS2_m(m, v21, v546, v550, v259, v522)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L70
	} else {
		goto L119
	}
L119:
	;
	if v561 != 0 {
		v778 = v561
		goto L3
	} else {
		goto L120
	}
L120:
	;
	goto L115
L121:
	;
	if v565 != 0 {
		v778 = v565
		goto L3
	} else {
		goto L122
	}
L122:
	;
	v568 = v530 + int32(1)
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 8, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 8, 4)))
	v573 = v569 + v570<<(uint(int32(3))%32)
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 4, 4)))
	if base.Ui32(v568) < base.Ui32(v574) {
		v527 = v573
		v529 = v570
		v530 = v568
		goto L113
	} else {
		goto L123
	}
L123:
	;
	goto L114
L124:
	;
	v623 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v618)), 0, 4)))
	v624 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v623)), 644, 4)))
	v625 = m.T0[v624].(func(*base.Module, int32) int32)(m, v618)
	mBase = m.M
	v626 = m.ExcPending
	if v626 != 0 {
		goto L126
	} else {
		goto L127
	}
L125:
	;
	{
		m.ExcTag = uint32(v614)
		m.ExcVals[0] = uint64(v615)
		m.ExcPending = 1
	}
	goto L43
L126:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v632 = m.ExcPending
	if v632 != 0 {
		goto L43
	} else {
		goto L128
	}
L127:
	;
	goto L125
L128:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L129:
	;
	goto L132
L130:
	;
	goto L131
L131:
	;
	{
		m.ExcTag = uint32(v652)
		m.ExcVals[0] = uint64(v653)
		m.ExcPending = 1
	}
	goto L12
L132:
	;
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 0, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 0, 4)))
	if v666 != 0 {
		goto L136
	} else {
		goto L137
	}
L133:
	;
	goto L131
L135:
	;
	goto L133
L136:
	;
	v669 = v666
	goto L139
L137:
	;
	v677 = v665
	goto L138
L138:
	;
	v680 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 0, 4))) = v680
	if v680 != 0 {
		goto L142
	} else {
		goto L143
	}
L139:
	;
	v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 4, 4))) = v671 - int32(16)
	v675 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v669)), 0, 4)))
	if v675 != 0 {
		v669 = v675
		goto L139
	} else {
		goto L141
	}
L140:
	;
	v677 = v669
	goto L138
L141:
	;
	goto L140
L142:
	;
	v684 = v680
	goto L145
L143:
	;
	v692 = v677
	goto L144
L144:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v692)), 0, 4))) = v695
	v697 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 4, 4))) = v697
	if v692 == v665 {
		goto L148
	} else {
		goto L149
	}
L145:
	;
	v686 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 4, 4))) = v686 - int32(16)
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 0, 4)))
	if v690 != 0 {
		v684 = v690
		goto L145
	} else {
		goto L147
	}
L146:
	;
	v692 = v684
	goto L144
L147:
	;
	goto L146
L148:
	;
	v701 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 12, 2))))
	v702 = v701
	goto L150
L149:
	;
	v702 = int32(0)
	goto L150
L150:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 24, 2))) = uint16(v702)
	goto L135
L151:
	;
	{
		m.ExcTag = uint32(v727)
		m.ExcVals[0] = uint64(v728)
		m.ExcPending = 1
	}
	goto L6
L152:
	;
	v761 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 1))) = uint8(v761)
	goto L155
L153:
	;
	goto L154
L154:
	;
	{
		m.ExcTag = uint32(v754)
		m.ExcVals[0] = uint64(v755)
		m.ExcPending = 1
	}
	goto L159
L155:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 4)))
	F_my_free(m, v763)
	mBase = m.M
	v765 = m.ExcPending
	if v765 != 0 {
		goto L157
	} else {
		goto L158
	}
L156:
	;
	goto L154
L157:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v773 = m.ExcPending
	if v773 != 0 {
		goto L159
	} else {
		goto L160
	}
L158:
	;
	goto L156
L159:
	;
	return int32(0)
L160:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L161:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793)), 0, 4)))
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 644, 4)))
	v800 = m.T0[v799].(func(*base.Module, int32) int32)(m, v793)
	mBase = m.M
	v801 = m.ExcPending
	if v801 != 0 {
		goto L163
	} else {
		goto L164
	}
L162:
	;
	v811 = v778
	goto L2
L163:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v807 = m.ExcPending
	if v807 != 0 {
		goto L159
	} else {
		goto L165
	}
L164:
	;
	goto L162
L165:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L166:
	;
	goto L167
L167:
	;
	v830 = v21 + int32(96)
	v834 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 0, 4)))
	v835 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 0, 4)))
	if v835 != 0 {
		goto L171
	} else {
		goto L172
	}
L168:
	;
	v879 = v811
	goto L1
L170:
	;
	goto L168
L171:
	;
	v838 = v835
	goto L174
L172:
	;
	v846 = v834
	goto L173
L173:
	;
	v849 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v846)), 0, 4))) = v849
	if v849 != 0 {
		goto L177
	} else {
		goto L178
	}
L174:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 4, 4))) = v840 - int32(16)
	v844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v838)), 0, 4)))
	if v844 != 0 {
		v838 = v844
		goto L174
	} else {
		goto L176
	}
L175:
	;
	v846 = v838
	goto L173
L176:
	;
	goto L175
L177:
	;
	v853 = v849
	goto L180
L178:
	;
	v861 = v846
	goto L179
L179:
	;
	v864 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v861)), 0, 4))) = v864
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 4, 4))) = v866
	if v861 == v834 {
		goto L183
	} else {
		goto L184
	}
L180:
	;
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 4, 4))) = v855 - int32(16)
	v859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 0, 4)))
	if v859 != 0 {
		v853 = v859
		goto L180
	} else {
		goto L182
	}
L181:
	;
	v861 = v853
	goto L179
L182:
	;
	goto L181
L183:
	;
	v870 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v830)), 12, 2))))
	v871 = v870
	goto L185
L184:
	;
	v871 = int32(0)
	goto L185
L185:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v834)), 24, 2))) = uint16(v871)
	goto L170
L186:
	;
	v896 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
	v899 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v896+int32(16))), 0, 8)))
	v904 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v905 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v905)), 12, 4)))
	m.T0[v906].(func(*base.Module, int32, int32, int32))(m, v58, base.B2i32(v899&int64(281474976710657) == int64(0)), v904)
	mBase = m.M
	v908 = m.ExcPending
	if v908 != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v915 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 1))))
	if v915 == int32(1) {
		goto L191
	} else {
		goto L192
	}
L188:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v914 = m.ExcPending
	if v914 != 0 {
		goto L159
	} else {
		goto L190
	}
L189:
	;
	goto L187
L190:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L191:
	;
	v918 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 172, 1))) = uint8(v918)
	goto L194
L192:
	;
	goto L193
L193:
	;
	m.G0 = v21 + int32(176)
	return v879
L194:
	;
	v920 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 156, 4)))
	F_my_free(m, v920)
	mBase = m.M
	v922 = m.ExcPending
	if v922 != 0 {
		goto L196
	} else {
		goto L197
	}
L195:
	;
	goto L193
L196:
	;
	m.ExcPending = 0
	m.G0 = v21
	F__ZSt9terminatev(m)
	mBase = m.M
	v928 = m.ExcPending
	if v928 != 0 {
		goto L159
	} else {
		goto L198
	}
L197:
	;
	goto L195
L198:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z12rec_validatePKhPKt(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int64
	_ = v57
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v190 int32
	_ = v190
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v233 int32
	_ = v233
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v253 int32
	_ = v253
	var v257 int32
	_ = v257
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v273 int32
	_ = v273
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v300 int32
	_ = v300
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v316 int32
	_ = v316
	var v317 int32
	_ = v317
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v326 int32
	_ = v326
	var v327 int32
	_ = v327
	var v329 int32
	_ = v329
	var v330 int64
	_ = v330
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v345 int32
	_ = v345
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v366 int32
	_ = v366
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v394 int32
	_ = v394
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v404 int64
	_ = v404
	var v408 int32
	_ = v408
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v418 int32
	_ = v418
	var v420 int32
	_ = v420
	var v423 int32
	_ = v423
	var v427 int32
	_ = v427
	v16 = m.G0
	v18 = v16 - int32(160)
	m.G0 = v18
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 4))) = v20
	if base.Ui32((v20-int32(1024))&int32(65535)) <= base.Ui32(int32(64512)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v18 + int32(160)
	return v427
L2:
	;
	F__ZN2ib5errorD2Ev(m, v35)
	mBase = m.M
	v423 = m.ExcPending
	if v423 != 0 {
		goto L6
	} else {
		goto L92
	}
L3:
	;
	v29 = v18 + int32(4)
	base.MemoryFill(m, v29, int32(0), int32(140))
	v35 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v29)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 2))))
	v64 = base.I32_extend16_s(v63)
	if v63&int32(40960) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L6:
	;
	return int32(0)
L7:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = int32(8919249)
	goto L8
L8:
	;
	v43 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v35, v18+int32(156))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v56 = int32(m.ExcTag)
	v57 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN2ib5errorD2Ev(m, v35)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L14
	}
L11:
	;
	v47 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v43, v18+int32(148))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L10
	} else {
		goto L12
	}
L12:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = int32(8500903)
	v53 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v47, v18+int32(156))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L2
L14:
	;
	{
		m.ExcTag = uint32(v56)
		m.ExcVals[0] = uint64(v57)
		m.ExcPending = 1
	}
	goto L6
L15:
	;
	v354 = int32(1)
	v356 = l1 + int32(4)
	v360 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v20<<(uint(v354)%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 4))) = v345
	if v360&int32(16383) != v345 {
		goto L75
	} else {
		goto L76
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 4))) = v287
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4))) = v286
	v300 = v18 + int32(4)
	base.MemoryFill(m, v300, int32(0), int32(140))
	v306 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v300)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L6
	} else {
		goto L64
	}
L17:
	;
	v155 = l0 - int32(3)
	v157 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 2))))
	v158 = int32(49152)
	v159 = v157 & v158
	if v159 == v158 {
		v190 = int32(0)
		goto L39
	} else {
		goto L40
	}
L18:
	;
	v71 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(4))), 0, 2))))
	v72 = int32(8)
	if base.Ui32(v20) <= base.Ui32(int32(base.Ui32((v71<<(uint(v72)%32)|int32(base.Ui32(v71)>>(uint(v72)%32)))&int32(2046))>>(uint(int32(1))%32))) {
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	v92 = l1 + int32(6)
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	if int32(0) <= v64 {
		v152 = v92
		v153 = v94
		goto L17
	} else {
		goto L25
	}
L21:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27621280, 0, 4)))
	v152 = l1 + int32(6)
	v153 = v85
	goto L17
L22:
	;
	goto L23
L23:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8884731), int32(8706121), int32(2192))
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L6
	} else {
		goto L24
	}
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	v97 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 0, 2))))
	if v97&int32(32768)|int32(16384) != int32(49152) {
		goto L27
	} else {
		goto L28
	}
L26:
	;
	v286 = int32(0)
	v287 = v105
	goto L16
L27:
	;
	v105 = v97 & int32(16383)
	if base.Ui32(v94) <= base.Ui32(v105) {
		goto L26
	} else {
		goto L30
	}
L28:
	;
	v108 = int32(0)
	goto L29
L29:
	;
	if v20 == int32(1) {
		v345 = v108
		goto L15
	} else {
		goto L31
	}
L30:
	;
	v108 = v105
	goto L29
L31:
	;
	v114 = v92
	v116 = int32(1)
	v118 = v108
	goto L32
L32:
	;
	v128 = v114 + int32(2)
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 2))))
	if v129&int32(32768)|int32(16384) == int32(49152) {
		v147 = v118
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v345 = v147
	goto L15
L34:
	;
	v149 = v116 + int32(1)
	if v20 != v149 {
		v114 = v128
		v116 = v149
		v118 = v147
		goto L32
	} else {
		goto L38
	}
L35:
	;
	v136 = int32(16383)
	v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 2))))
	v141 = v129&v136 - v138&v136
	if base.Ui32(int32(-3)) < base.Ui32(v141) {
		v147 = v118
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if base.Ui32(v94) <= base.Ui32(v141) {
		v286 = v116
		v287 = v141
		goto L16
	} else {
		goto L37
	}
L37:
	;
	v147 = v141 + v118
	goto L34
L38:
	;
	goto L33
L39:
	;
	if v20 == int32(1) {
		v345 = v190
		goto L15
	} else {
		goto L49
	}
L40:
	;
	if v159 == int32(32768) {
		goto L42
	} else {
		goto L43
	}
L41:
	;
	v178 = int32(8)
	v180 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-v178)), 0, 2))))
	v190 = (v180<<(uint(v178)%32) | int32(base.Ui32(v180)>>(uint(v178)%32))) & int32(16383)
	goto L39
L42:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v164&int32(1) == int32(0) {
		goto L41
	} else {
		goto L45
	}
L43:
	;
	goto L44
L44:
	;
	v175 = v157 & int32(16383)
	if base.Ui32(v175) < base.Ui32(v153) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(7))), 0, 1))))
	v190 = v171 & int32(127)
	goto L39
L46:
	;
	v190 = v175
	goto L39
L47:
	;
	goto L48
L48:
	;
	v286 = int32(0)
	v287 = v175
	goto L16
L49:
	;
	v202 = l0 - int32(10)
	v204 = int32(-1)
	v206 = v190
	v209 = l1 + int32(6)
	goto L50
L50:
	;
	v216 = v209 + int32(2)
	v217 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 0, 2))))
	v219 = v217 & int32(49152)
	if v219 == int32(32768) {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	v286 = int32(0) - v204
	v287 = v229
	goto L16
L52:
	;
	goto L51
L53:
	;
	v278 = v204 - int32(1)
	if v278 != int32(0)-v20 {
		v202 = v202 - int32(2)
		v204 = v278
		v206 = v273
		v209 = v216
		goto L50
	} else {
		goto L63
	}
L54:
	;
	if base.Ui32(v153) <= base.Ui32(v229) {
		goto L52
	} else {
		goto L62
	}
L55:
	;
	v233 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 1))))
	if v233&int32(1) != 0 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	if v219 == int32(49152) {
		v273 = v206
		goto L53
	} else {
		goto L57
	}
L57:
	;
	v224 = int32(16383)
	v226 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 2))))
	v229 = v217&v224 - v226&v224
	switch v229 + int32(2) {
	case 0:
		v273 = v206
		goto L53
	case 1:
		goto L55
	default:
		goto L54
	}
L58:
	;
	v273 = v265 - v267 + v206
	goto L53
L59:
	;
	v236 = l0 + v204
	v239 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236-int32(7))), 0, 1))))
	v240 = int32(127)
	v244 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236-int32(6))), 0, 1))))
	v265 = v239 & v240
	v267 = v244 & v240
	goto L58
L60:
	;
	goto L61
L61:
	;
	v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202)), 0, 2))))
	v248 = int32(8)
	v253 = int32(16383)
	v257 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v202+int32(2))), 0, 2))))
	v265 = (v247<<(uint(v248)%32) | int32(base.Ui32(v247)>>(uint(v248)%32))) & v253
	v267 = (v257<<(uint(v248)%32) | int32(base.Ui32(v257)>>(uint(v248)%32))) & v253
	goto L58
L62:
	;
	v273 = v229 + v206
	goto L53
L63:
	;
	v345 = v273
	goto L15
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = int32(8926234)
	goto L65
L65:
	;
	v312 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v306, v18+int32(156))
	mBase = m.M
	v313 = m.ExcPending
	if v313 != 0 {
		goto L67
	} else {
		goto L68
	}
L66:
	;
	F__ZN2ib5errorD2Ev(m, v306)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L6
	} else {
		goto L73
	}
L67:
	;
	v329 = int32(m.ExcTag)
	v330 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN2ib5errorD2Ev(m, v306)
	mBase = m.M
	v334 = m.ExcPending
	if v334 != 0 {
		goto L6
	} else {
		goto L72
	}
L68:
	;
	v316 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v312, v18+int32(144))
	mBase = m.M
	v317 = m.ExcPending
	if v317 != 0 {
		goto L67
	} else {
		goto L69
	}
L69:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = int32(8921885)
	v322 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v316, v18+int32(156))
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L67
	} else {
		goto L70
	}
L70:
	;
	v326 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v322, v18+int32(152))
	mBase = m.M
	v327 = m.ExcPending
	if v327 != 0 {
		goto L67
	} else {
		goto L71
	}
L71:
	;
	goto L66
L72:
	;
	{
		m.ExcTag = uint32(v329)
		m.ExcVals[0] = uint64(v330)
		m.ExcPending = 1
	}
	goto L6
L73:
	;
	v427 = int32(0)
	goto L1
L74:
	;
	F__ZN2ib5errorD2Ev(m, v372)
	mBase = m.M
	v420 = m.ExcPending
	if v420 != 0 {
		goto L6
	} else {
		goto L91
	}
L75:
	;
	v366 = v18 + int32(4)
	base.MemoryFill(m, v366, int32(0), int32(140))
	v372 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v366)
	mBase = m.M
	v373 = m.ExcPending
	if v373 != 0 {
		goto L6
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	if v64 < int32(0) {
		v427 = v354
		goto L1
	} else {
		goto L87
	}
L78:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = int32(8925979)
	goto L79
L79:
	;
	v378 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v372, v18+int32(156))
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L81
	} else {
		goto L82
	}
L81:
	;
	v403 = int32(m.ExcTag)
	v404 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN2ib5errorD2Ev(m, v372)
	mBase = m.M
	v408 = m.ExcPending
	if v408 != 0 {
		goto L6
	} else {
		goto L86
	}
L82:
	;
	v382 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v378, v18+int32(152))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L81
	} else {
		goto L83
	}
L83:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = int32(8921884)
	v388 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v382, v18+int32(156))
	mBase = m.M
	v389 = m.ExcPending
	if v389 != 0 {
		goto L81
	} else {
		goto L84
	}
L84:
	;
	v390 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))))
	v394 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356+v390<<(uint(int32(1))%32))), 0, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 156, 4))) = v394 & int32(16383)
	v400 = F__ZN2ib6loggerlsImEERS0_RKT_(m, v388, v18+int32(156))
	mBase = m.M
	v401 = m.ExcPending
	if v401 != 0 {
		goto L81
	} else {
		goto L85
	}
L85:
	;
	goto L74
L86:
	;
	{
		m.ExcTag = uint32(v403)
		m.ExcVals[0] = uint64(v404)
		m.ExcPending = 1
	}
	goto L6
L87:
	;
	v412 = F__ZL16rec_validate_oldPKh(m, l0)
	mBase = m.M
	v413 = m.ExcPending
	if v413 != 0 {
		goto L6
	} else {
		goto L88
	}
L88:
	;
	if v412 != 0 {
		v427 = v354
		goto L1
	} else {
		goto L89
	}
L89:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8884866), int32(8706121), int32(2222))
	mBase = m.M
	v418 = m.ExcPending
	if v418 != 0 {
		goto L6
	} else {
		goto L90
	}
L90:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L91:
	;
	v427 = int32(0)
	goto L1
L92:
	;
	v427 = int32(0)
	goto L1
}
func F__Z12row_log_freeP9row_log_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v15 int64
	_ = v15
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v35 int64
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	v2 = int32(0)
	v7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27569476), int32(0), 4)))))
	if v7&int32(67108864) == v2 {
	} else {
		v15 = base.AtomicRmwAdd64(m, int32(17880), int32(27550640), int64(-1))
		v17 = v15 - int64(1)
		v19 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568536, 0, 8)))
		if base.Ui64(v19) <= base.Ui64(v17) {
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27568536, 0, 8))) = v17
		}
	}
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131232, 4)))
	if v24 != 0 {
		if v24 == int32(0) {
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v28 == int32(0) {
			} else {
				v32 = F_malloc_usable_size(m, v24)
				mBase = m.M
				v35 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v32))
			}
		}
		F_dlfree(m, v24)
		mBase = m.M
	} else {
	}
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v37 != 0 {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		v41 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v39)
		F_my_large_free(m, v37, v39)
		mBase = m.M
		v43 = m.ExcPending
		if v43 != 0 {
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = int32(0)
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65648, 4)))
			if v47 != 0 {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65656, 4)))
				v51 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v49)
				F_my_large_free(m, v47, v49)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65648, 4))) = int32(0)
					F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, l0)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131220, 4)))
						if v59 != 0 {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131216, 4)))
							F_my_large_free(m, v59, v60)
							mBase = m.M
							v62 = m.ExcPending
							if v62 != 0 {
								return
							} else {
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
								if v63 != 0 {
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
									F_my_large_free(m, v63, v64)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return
									} else {
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
										if l0 == int32(0) {
										} else {
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
											if v78 == int32(0) {
											} else {
												v82 = F_malloc_usable_size(m, l0)
												mBase = m.M
												v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
											}
										}
										F_dlfree(m, l0)
										mBase = m.M
										return
									}
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
									if l0 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v78 == int32(0) {
										} else {
											v82 = F_malloc_usable_size(m, l0)
											mBase = m.M
											v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
										}
									}
									F_dlfree(m, l0)
									mBase = m.M
									return
								}
							}
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
							if v63 != 0 {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
								F_my_large_free(m, v63, v64)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
									if l0 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v78 == int32(0) {
										} else {
											v82 = F_malloc_usable_size(m, l0)
											mBase = m.M
											v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
										}
									}
									F_dlfree(m, l0)
									mBase = m.M
									return
								}
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								if l0 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v78 == int32(0) {
									} else {
										v82 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								return
							}
						}
					}
				}
			} else {
				F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, l0)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131220, 4)))
					if v59 != 0 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131216, 4)))
						F_my_large_free(m, v59, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
							if v63 != 0 {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
								F_my_large_free(m, v63, v64)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
									if l0 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v78 == int32(0) {
										} else {
											v82 = F_malloc_usable_size(m, l0)
											mBase = m.M
											v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
										}
									}
									F_dlfree(m, l0)
									mBase = m.M
									return
								}
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								if l0 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v78 == int32(0) {
									} else {
										v82 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								return
							}
						}
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
						if v63 != 0 {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
							F_my_large_free(m, v63, v64)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								if l0 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v78 == int32(0) {
									} else {
										v82 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								return
							}
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							if l0 == int32(0) {
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v78 == int32(0) {
								} else {
									v82 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							return
						}
					}
				}
			}
		}
	} else {
		v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65648, 4)))
		if v47 != 0 {
			v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65656, 4)))
			v51 = base.AtomicRmwSub32(m, int32(0), int32(27549892), v49)
			F_my_large_free(m, v47, v49)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65648, 4))) = int32(0)
				F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, l0)
				mBase = m.M
				v58 = m.ExcPending
				if v58 != 0 {
					return
				} else {
					v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131220, 4)))
					if v59 != 0 {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131216, 4)))
						F_my_large_free(m, v59, v60)
						mBase = m.M
						v62 = m.ExcPending
						if v62 != 0 {
							return
						} else {
							v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
							if v63 != 0 {
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
								F_my_large_free(m, v63, v64)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return
								} else {
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
									if l0 == int32(0) {
									} else {
										v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
										if v78 == int32(0) {
										} else {
											v82 = F_malloc_usable_size(m, l0)
											mBase = m.M
											v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
										}
									}
									F_dlfree(m, l0)
									mBase = m.M
									return
								}
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								if l0 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v78 == int32(0) {
									} else {
										v82 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								return
							}
						}
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
						if v63 != 0 {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
							F_my_large_free(m, v63, v64)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								if l0 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v78 == int32(0) {
									} else {
										v82 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								return
							}
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							if l0 == int32(0) {
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v78 == int32(0) {
								} else {
									v82 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							return
						}
					}
				}
			}
		} else {
			F__Z26row_merge_file_destroy_lowRK13pfs_os_file_t(m, l0)
			mBase = m.M
			v58 = m.ExcPending
			if v58 != 0 {
				return
			} else {
				v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131220, 4)))
				if v59 != 0 {
					v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 131216, 4)))
					F_my_large_free(m, v59, v60)
					mBase = m.M
					v62 = m.ExcPending
					if v62 != 0 {
						return
					} else {
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
						if v63 != 0 {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
							F_my_large_free(m, v63, v64)
							mBase = m.M
							v66 = m.ExcPending
							if v66 != 0 {
								return
							} else {
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
								if l0 == int32(0) {
								} else {
									v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
									if v78 == int32(0) {
									} else {
										v82 = F_malloc_usable_size(m, l0)
										mBase = m.M
										v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
									}
								}
								F_dlfree(m, l0)
								mBase = m.M
								return
							}
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							if l0 == int32(0) {
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v78 == int32(0) {
								} else {
									v82 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							return
						}
					}
				} else {
					v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65644, 4)))
					if v63 != 0 {
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65640, 4)))
						F_my_large_free(m, v63, v64)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return
						} else {
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
							if l0 == int32(0) {
							} else {
								v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
								if v78 == int32(0) {
								} else {
									v82 = F_malloc_usable_size(m, l0)
									mBase = m.M
									v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
								}
							}
							F_dlfree(m, l0)
							mBase = m.M
							return
						}
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4)))
						if l0 == int32(0) {
						} else {
							v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v78 == int32(0) {
							} else {
								v82 = F_malloc_usable_size(m, l0)
								mBase = m.M
								v85 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v82))
							}
						}
						F_dlfree(m, l0)
						mBase = m.M
						return
					}
				}
			}
		}
	}
}
func F__Z12trans_commitP3THD(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v25 int64
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int64
	_ = v36
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v47 int32
	_ = v47
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7536, 4)))
	if v5 != 0 {
		v7 = int32(0)
		F_my_error(m, int32(1422), v7, v7)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			return int32(1)
		}
	} else {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 40, 4)))
		if v16 != 0 {
			F__ZNK9XID_STATE14er_xaer_rmfailEv(m, v15+int32(40))
			mBase = m.M
			v20 = m.ExcPending
			if v20 != 0 {
				return int32(0)
			} else {
				return int32(1)
			}
		} else {
			v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8)))
			v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18549808, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = base.I64_rotl(v25, int64(32))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4))) = v29 & int32(-8194)
			v34 = F__Z15ha_commit_transP3THDb(m, l0, int32(1))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v36 & int64(-9437185)
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9936, 4)))
				v41 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 16, 4))) = v41
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 12, 1))) = uint8(v41)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 4, 1))) = uint8(v41)
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4140, 4))) = v41
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7164, 8))) = v23
				return base.B2i32(v34 != v41)
			}
		}
	}
}
