package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25alter_templ_needs_rebuildPK5TABLEPK18Alter_inplace_infoPK12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 64, 4)))
	if v13 == int32(18586424) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v20 = int32(base.Ui32(v16)>>(uint(int32(10))%32)) & int32(1023)
	if v20 == int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 4)))
	v26 = l0
	goto L5
L5:
	;
	v37 = v13
	goto L7
L6:
	;
	goto L1
L7:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 16, 8)))
	v45 = v20
	v46 = v23 + int32(4)
	goto L10
L8:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	if v63 != 0 {
		v26 = v26 + int32(4)
		goto L5
	} else {
		goto L17
	}
L9:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
	if v60 != int32(18586424) {
		v37 = v60
		goto L7
	} else {
		goto L16
	}
L10:
	;
	v52 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 2))))
	if base.Ui64(v43) <= base.Ui64(v52) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	return int32(1)
L12:
	;
	v57 = v45 - int32(1)
	if v57 != 0 {
		v45 = v57
		v46 = v46 + int32(20)
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	goto L11
L15:
	;
	goto L9
L16:
	;
	goto L8
L17:
	;
	goto L6
}
func F__ZL25binlog_truncate_trx_cacheP3THDP17binlog_cache_mngrb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v65 int64
	_ = v65
	var v67 int32
	_ = v67
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v79 int64
	_ = v79
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v102 int64
	_ = v102
	var v107 int64
	_ = v107
	var v111 int64
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v119 int64
	_ = v119
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v127 int64
	_ = v127
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v142 int64
	_ = v142
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v152 int64
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27467628, 0, 4)))
	if v12 != int32(1) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
	if v15 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v177 = int32(0)
	goto L3
L3:
	;
	return v177
L4:
	;
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 36, 4)))
	m.T0[v17].(func(*base.Module, int32))(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L6
L6:
	;
	v25 = l1 + int32(272)
	v26 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9624, 1))) = uint8(v26)
	if l2 == v26 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	return int32(0)
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = int32(0)
	goto L6
L9:
	;
	v65 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 488, 8)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v67 == int32(0) {
		goto L24
	} else {
		goto L25
	}
L10:
	;
	v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1906, 1))))
	if v31&int32(24) != 0 {
		goto L9
	} else {
		goto L13
	}
L11:
	;
	goto L12
L12:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 509, 1))))
	if v34 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	goto L12
L14:
	;
	v37 = F__ZN13MYSQL_BIN_LOG14write_incidentEP3THD(m, l0)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L7
	} else {
		goto L17
	}
L15:
	;
	v39 = v26
	goto L16
L16:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	if v41 != 0 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	v39 = v37
	goto L16
L18:
	;
	v58 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1225, 2))) = uint16(v58)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1213, 2))) = uint16(v58)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1192, 8))) = int64(0)
	return v39
L19:
	;
	F__ZN17binlog_cache_data23reset_for_engine_binlogEv(m, v25)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L7
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	F__ZN17binlog_cache_data5resetEv(m, v25)
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1208, 4))) = l1 + int32(1204)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1200, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 8))) = int64(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = int32(9368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 308, 4))) = l1
	goto L18
L23:
	;
	v56 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 680, 1))) = uint8(v56)
	goto L18
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 408, 4))) = int32(0)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
	if v72 != 0 {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v94 = l1 + int32(1204)
	goto L32
L27:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 0, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 36, 4)))
	m.T0[v74].(func(*base.Module, int32))(m, v72)
	mBase = m.M
	v76 = m.ExcPending
	if v76 != 0 {
		goto L7
	} else {
		goto L30
	}
L28:
	;
	goto L29
L29:
	;
	v79 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4))))
	v83 = F_reinit_io_cache(m, v25, int32(2), v65+v79, int32(0))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L7
	} else {
		goto L31
	}
L30:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = int32(0)
	goto L29
L31:
	;
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 8))) = v85
	return int32(0)
L32:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	if v101 != 0 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1208, 4))) = v94
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 8)))
	if base.Ui64(v107) <= base.Ui64(v65) {
		goto L38
	} else {
		goto L39
	}
L34:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 8, 8)))
	if base.Ui64(v102) <= base.Ui64(v65) {
		v94 = v101
		goto L32
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	goto L36
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 408, 4))) = int32(0)
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 488, 8)))
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
	if v112 != 0 {
		goto L41
	} else {
		goto L42
	}
L39:
	;
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 408, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 488, 8))) = v107
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
	if v134 != 0 {
		goto L46
	} else {
		goto L47
	}
L41:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 36, 4)))
	m.T0[v114].(func(*base.Module, int32))(m, v112)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L7
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v119 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4))))
	v123 = F_reinit_io_cache(m, v25, int32(2), v111+v119, int32(0))
	mBase = m.M
	v124 = m.ExcPending
	if v124 != 0 {
		goto L7
	} else {
		goto L45
	}
L44:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = int32(0)
	goto L43
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = int32(9368)
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 8))) = v127
	return int32(0)
L46:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v134)), 0, 4)))
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 36, 4)))
	m.T0[v136].(func(*base.Module, int32))(m, v134)
	mBase = m.M
	v138 = m.ExcPending
	if v138 != 0 {
		goto L7
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v141 = int32(0)
	v142 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 528, 4))))
	v146 = F_reinit_io_cache(m, v25, int32(2), v107+v142, v141)
	mBase = m.M
	v147 = m.ExcPending
	if v147 != 0 {
		goto L7
	} else {
		goto L50
	}
L49:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4))) = int32(0)
	goto L48
L50:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 272, 8))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 464, 8))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 372, 4))) = int32(9368)
	v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 512, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 280, 8))) = v152
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 296, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 312, 4))) = v154
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 300, 4))) = v154
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 412, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 316, 4))) = v154 + v157 - base.I32_wrap_i64(v65)&int32(4095)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27397800, 0, 4)))
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 196, 4)))
	m.T0[v171].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1+int32(448), l1+int32(1200), int32(0))
	mBase = m.M
	v173 = m.ExcPending
	if v173 != 0 {
		goto L7
	} else {
		goto L51
	}
L51:
	;
	v177 = v141
	goto L3
}
func F__ZL25fil_crypt_read_crypt_dataP11fil_space_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v92 int64
	_ = v92
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v117 int32
	_ = v117
	var v118 int64
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	v7 = m.G0
	v9 = v7 - int32(720)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	if v11 != 0 {
		m.G0 = v9 + int32(720)
		return
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		if v12 != 0 {
			m.G0 = v9 + int32(720)
			return
		} else {
			v13 = int32(18741572)
			v14 = F___pthread_mutex_lock(m, v13)
			mBase = m.M
			F__ZN11fil_space_t10read_page0EPKhb(m, l0)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v17 = F___pthread_mutex_unlock(m, v13)
				mBase = m.M
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
				if v24 == int32(0) {
					m.G0 = v9 + int32(720)
					return
				} else {
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4)))
					if v27&int32(16) == int32(0) {
						v36 = int32(base.Ui32(v27)>>(uint(int32(1))%32)) & int32(7)
						if v36 != 0 {
							v39 = int32(512) << (uint(v36) % 32)
						} else {
							v39 = int32(0)
						}
						v41 = v39
					} else {
						v41 = int32(0)
					}
					v42 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 688, 4))) = v42
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v42
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 24, 8))) = int64(68719476736)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = v42
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 704, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 20, 4))) = v9 + int32(32)
					v57 = v9 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4))) = v57
					v60 = v9 + int32(172)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v60
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v57
					v64 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 688, 4))) = v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 160, 4))) = v64
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 2))) = uint16(v64)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v64
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 696, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = v64
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 712, 4))) = v64
					v81 = v9 + int32(164)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 176, 4))) = v81
					v84 = v9 + int32(172)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 168, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 164, 4))) = v84
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 172, 4))) = v81
					v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))))
					v90 = v88 & int32(192)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 6, 1))) = uint8(v90)
					v92 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))))
					v96 = int32(0)
					v99 = F__Z16buf_page_get_gen9page_id_tm14rw_lock_type_tP11buf_block_tmP5mtr_tP7dberr_t(m, v92<<(uint(int64(32))%64), int32(1), v96, int32(16), v9, v96)
					mBase = m.M
					v100 = m.ExcPending
					if v100 != 0 {
						v117 = int32(m.ExcTag)
						v118 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v9
						F__ZN5mtr_tD2Ev(m, v9)
						mBase = m.M
						v122 = m.ExcPending
						if v122 != 0 {
						} else {
							{
								m.ExcTag = uint32(v117)
								m.ExcVals[0] = uint64(v118)
								m.ExcPending = 1
							}
						}
						return
					} else {
						if v99 != 0 {
							v102 = F___pthread_mutex_lock(m, int32(18741572))
							mBase = m.M
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
							if v103 != 0 {
								v113 = F___pthread_mutex_unlock(m, int32(18741572))
								mBase = m.M
								F__ZN5mtr_t6commitEv(m, v9)
								mBase = m.M
								v115 = m.ExcPending
								if v115 != 0 {
									v117 = int32(m.ExcTag)
									v118 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v9
									F__ZN5mtr_tD2Ev(m, v9)
									mBase = m.M
									v122 = m.ExcPending
									if v122 != 0 {
									} else {
										{
											m.ExcTag = uint32(v117)
											m.ExcVals[0] = uint64(v118)
											m.ExcPending = 1
										}
									}
									return
								} else {
									F__ZN5mtr_tD2Ev(m, v9)
									mBase = m.M
									v125 = m.ExcPending
									if v125 != 0 {
										return
									} else {
										m.G0 = v9 + int32(720)
										return
									}
								}
							} else {
								v105 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(92), 4)))))
								if base.Ui32(int32(1073741823)) < base.Ui32(v105) {
									v113 = F___pthread_mutex_unlock(m, int32(18741572))
									mBase = m.M
									F__ZN5mtr_t6commitEv(m, v9)
									mBase = m.M
									v115 = m.ExcPending
									if v115 != 0 {
										v117 = int32(m.ExcTag)
										v118 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZN5mtr_tD2Ev(m, v9)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
										} else {
											{
												m.ExcTag = uint32(v117)
												m.ExcVals[0] = uint64(v118)
												m.ExcPending = 1
											}
										}
										return
									} else {
										F__ZN5mtr_tD2Ev(m, v9)
										mBase = m.M
										v125 = m.ExcPending
										if v125 != 0 {
											return
										} else {
											m.G0 = v9 + int32(720)
											return
										}
									}
								} else {
									v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 168, 4)))
									v109 = F__Z25fil_space_read_crypt_datamPKh(m, v41, v108)
									mBase = m.M
									v110 = m.ExcPending
									if v110 != 0 {
										v117 = int32(m.ExcTag)
										v118 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v9
										F__ZN5mtr_tD2Ev(m, v9)
										mBase = m.M
										v122 = m.ExcPending
										if v122 != 0 {
										} else {
											{
												m.ExcTag = uint32(v117)
												m.ExcVals[0] = uint64(v118)
												m.ExcPending = 1
											}
										}
										return
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v109
										v113 = F___pthread_mutex_unlock(m, int32(18741572))
										mBase = m.M
										F__ZN5mtr_t6commitEv(m, v9)
										mBase = m.M
										v115 = m.ExcPending
										if v115 != 0 {
											v117 = int32(m.ExcTag)
											v118 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v9
											F__ZN5mtr_tD2Ev(m, v9)
											mBase = m.M
											v122 = m.ExcPending
											if v122 != 0 {
											} else {
												{
													m.ExcTag = uint32(v117)
													m.ExcVals[0] = uint64(v118)
													m.ExcPending = 1
												}
											}
											return
										} else {
											F__ZN5mtr_tD2Ev(m, v9)
											mBase = m.M
											v125 = m.ExcPending
											if v125 != 0 {
												return
											} else {
												m.G0 = v9 + int32(720)
												return
											}
										}
									}
								}
							}
						} else {
							F__ZN5mtr_t6commitEv(m, v9)
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								v117 = int32(m.ExcTag)
								v118 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v9
								F__ZN5mtr_tD2Ev(m, v9)
								mBase = m.M
								v122 = m.ExcPending
								if v122 != 0 {
								} else {
									{
										m.ExcTag = uint32(v117)
										m.ExcVals[0] = uint64(v118)
										m.ExcPending = 1
									}
								}
								return
							} else {
								F__ZN5mtr_tD2Ev(m, v9)
								mBase = m.M
								v125 = m.ExcPending
								if v125 != 0 {
									return
								} else {
									m.G0 = v9 + int32(720)
									return
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZL25fill_schema_table_by_openP3THDP11st_mem_rootbP5TABLEP15st_schema_tableP25st_mysql_const_lex_stringS8_P18Open_tables_backupb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v195 int32
	_ = v195
	var v199 int32
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v212 int32
	_ = v212
	var v219 int32
	_ = v219
	var v220 int64
	_ = v220
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	v10 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(4928)
	m.G0 = v18
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4924, 2))) = uint16(v10)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4920, 4))) = int32(3)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4916, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4912, 4))) = v10
	v27 = int32(16782440)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4908, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4888, 4))) = v27
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v33 = F__ZN3LEXC2Ev(m, v18+int32(96))
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4))) = v18 + int32(4908)
	goto L3
L3:
	;
	v42 = v18 + int32(4908)
	v44 = v18 + int32(4888)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 4))) = v45
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 4, 4))) = v47
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 12, 4))) = v49
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v51
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v53
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v55
	goto L6
L4:
	;
	v226 = F__ZN3LEXD2Ev(m, v33)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L1
	} else {
		goto L61
	}
L5:
	;
	v219 = int32(m.ExcTag)
	v220 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	v223 = F__ZN3LEXD2Ev(m, v33)
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L1
	} else {
		goto L60
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v33
	F__Z9lex_startP3THD(m, l0)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 4, 4)))
	v61 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4162, 1))) = uint8(v61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 4, 4))) = v60
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 2384, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 2384, 4))) = v64
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 4)))
	v69 = F_strmake_root(m, v66, v67, v68)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L5
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 4))) = v69
	if v69 != 0 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v73 = v68
	goto L11
L10:
	;
	v73 = int32(0)
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 92, 4))) = v73
	v75 = int32(1)
	if v69 == int32(0) {
		v173 = v75
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v177 = F__ZN18st_select_lex_unit7cleanupEv(m, v33+int32(120))
	mBase = m.M
	v178 = m.ExcPending
	if v178 != 0 {
		goto L5
	} else {
		goto L54
	}
L13:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4)))
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 4, 4)))
	v81 = F_strmake_root(m, v78, v79, v80)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v81
	if v81 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v85 = v80
	goto L17
L16:
	;
	v85 = int32(0)
	goto L17
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 84, 4))) = v85
	if v81 == int32(0) {
		v173 = v75
		goto L12
	} else {
		goto L18
	}
L18:
	;
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	goto L19
L19:
	;
	v90 = m.G1
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90+int32(372))), 0, 4)))
	goto L22
L20:
	;
	if v95 != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	m.ExcPending = 0
	m.G0 = v18
	F__ZSt9terminatev(m)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L5
	} else {
		goto L24
	}
L22:
	;
	v95 = F_thd_alloc(m, v93, int32(20))
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L21
	} else {
		goto L23
	}
L23:
	;
	goto L20
L24:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 4))) = int32(0)
	v105 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8))) = v105
	v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 88, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v107
	goto L27
L26:
	;
	goto L27
L27:
	;
	v109 = int32(0)
	v111 = int32(3)
	v115 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v89, l0, v95, v109, v109, v111, v111, v109, v109)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L5
	} else {
		goto L28
	}
L28:
	;
	if v115 == int32(0) {
		v173 = v75
		goto L12
	} else {
		goto L29
	}
L29:
	;
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 132, 4)))
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 324, 4)))
	if l2 != 0 {
		goto L31
	} else {
		goto L32
	}
L30:
	;
	v125 = F__Z31open_tables_only_view_structureP3THDP10TABLE_LISTb(m, l0, v120, l8)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L5
	} else {
		goto L35
	}
L31:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l7)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = v121
	goto L30
L32:
	;
	goto L33
L33:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 736, 4))) = v123
	goto L30
L34:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 556, 4)))
	if v156 == int32(5) {
		goto L49
	} else {
		goto L50
	}
L35:
	;
	if v125 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 40, 4)))
	v131 = v129 & int32(4194304)
	if l2 != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	if v131 == int32(0) {
		v173 = v75
		goto L12
	} else {
		goto L48
	}
L38:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 556, 4)))
	if v133 != int32(5) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4)))
	if v136 == int32(1146) {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	if v131 != 0 {
		goto L34
	} else {
		goto L46
	}
L41:
	;
	F__ZN3THD11clear_errorEb(m, l0)
	mBase = m.M
	v145 = m.ExcPending
	if v145 != 0 {
		goto L5
	} else {
		goto L45
	}
L42:
	;
	if v136 == int32(4089) {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	if v136 != int32(1347) {
		goto L40
	} else {
		goto L44
	}
L44:
	;
	goto L41
L45:
	;
	v173 = int32(0)
	goto L12
L46:
	;
	F__Z24convert_error_to_warningP3THD(m, l0)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L5
	} else {
		goto L47
	}
L47:
	;
	v173 = int32(0)
	goto L12
L48:
	;
	goto L34
L49:
	;
	F__ZL24get_table_engine_for_i_sP3THDPcP10TABLE_LISTPK25st_mysql_const_lex_stringS6_(m, l0, v18, v120, v18+int32(88), v18+int32(80))
	mBase = m.M
	v164 = m.ExcPending
	if v164 != 0 {
		goto L5
	} else {
		goto L52
	}
L50:
	;
	goto L51
L51:
	;
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4)))
	v166 = m.T0[v165].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v120, l3, v125, l5, l6)
	mBase = m.M
	v167 = m.ExcPending
	if v167 != 0 {
		goto L5
	} else {
		goto L53
	}
L52:
	;
	goto L51
L53:
	;
	v173 = base.B2i32(v166 != int32(0))
	goto L12
L54:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	F__Z7lex_endP3LEX(m, v179)
	mBase = m.M
	v181 = m.ExcPending
	if v181 != 0 {
		goto L5
	} else {
		goto L55
	}
L55:
	;
	F__ZN11Query_arena10free_itemsEv(m, l0+int32(12))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L5
	} else {
		goto L56
	}
L56:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 212, 4))) = int32(0)
	v188 = F__Z19close_thread_tablesP3THD(m, l0)
	mBase = m.M
	v189 = m.ExcPending
	if v189 != 0 {
		goto L5
	} else {
		goto L57
	}
L57:
	;
	F__ZN11MDL_context21rollback_to_savepointERK13MDL_savepoint(m, l0+int32(296), l7+int32(40))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L5
	} else {
		goto L58
	}
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4))) = v30
	v199 = v18 + int32(4908)
	v201 = v18 + int32(4888)
	v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 8, 4))) = v202
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 4, 4))) = v204
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v199)), 12, 4))) = v206
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v208
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v210
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v212
	goto L59
L59:
	;
	goto L4
L60:
	;
	{
		m.ExcTag = uint32(v219)
		m.ExcVals[0] = uint64(v220)
		m.ExcPending = 1
	}
	goto L1
L61:
	;
	m.G0 = v18 + int32(4928)
	return v173
}
