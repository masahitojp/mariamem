package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetTimeString(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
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
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v119 int32
	_ = v119
	var v123 int64
	_ = v123
	var v124 int64
	_ = v124
	var v127 int64
	_ = v127
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v142 int32
	_ = v142
	v6 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(80)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4))) = v6
	v20 = F_ExtractDate(m, l0, l1&int32(255), v10+int32(32), v10+int32(28), l4)
	mBase = m.M
	if v20 == v6 {
		v142 = v6
		m.G0 = v10 + int32(80)
		return v142
	} else {
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 4)))
		v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v23)), 0, 1))))
		if v25 != int32(90) {
			v142 = v6
			m.G0 = v10 + int32(80)
			return v142
		} else {
			v28 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v28)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 48, 4)))
			switch v30 {
			case 0:
				v31 = F_strlen(m, l2)
				mBase = m.M
				v32 = v31 + l2
				v33 = int32(8922008)
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8922008, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 1))) = uint8(v34)
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8922008, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v36
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 1:
				v38 = F_strlen(m, l2)
				mBase = m.M
				v39 = v38 + l2
				v40 = int32(8926751)
				v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8926751, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8926751, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4))) = v43
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 2:
				v45 = F_strlen(m, l2)
				mBase = m.M
				v46 = v45 + l2
				v47 = int32(8920703)
				v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8920703, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 1))) = uint8(v48)
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8920703, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v50
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 3:
				v52 = F_strlen(m, l2)
				mBase = m.M
				v53 = v52 + l2
				v54 = int32(8919330)
				v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8919330, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 1))) = uint8(v55)
				v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8919330, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v57
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 4:
				v59 = F_strlen(m, l2)
				mBase = m.M
				v60 = v59 + l2
				v61 = int32(8917194)
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8917194, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 4, 1))) = uint8(v62)
				v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8917194, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4))) = v64
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 5:
				v66 = F_strlen(m, l2)
				mBase = m.M
				v67 = v66 + l2
				v68 = int32(8920989)
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8920989, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 4, 1))) = uint8(v69)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8920989, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4))) = v71
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 6:
				v73 = F_strlen(m, l2)
				mBase = m.M
				v74 = v73 + l2
				v75 = int32(8922087)
				v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8922087, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 1))) = uint8(v76)
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8922087, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = v78
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 7:
				v80 = F_strlen(m, l2)
				mBase = m.M
				v81 = v80 + l2
				v82 = int32(8922326)
				v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8922326, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 4, 1))) = uint8(v83)
				v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8922326, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 4))) = v85
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 8:
				v87 = F_strlen(m, l2)
				mBase = m.M
				v88 = v87 + l2
				v89 = int32(8920851)
				v90 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8920851, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 1))) = uint8(v90)
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8920851, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 0, 4))) = v92
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 9:
				v94 = F_strlen(m, l2)
				mBase = m.M
				v95 = v94 + l2
				v96 = int32(8918306)
				v97 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8918306, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 4, 1))) = uint8(v97)
				v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8918306, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 4))) = v99
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 10:
				v101 = F_strlen(m, l2)
				mBase = m.M
				v102 = v101 + l2
				v103 = int32(8917759)
				v104 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8917759, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 4, 1))) = uint8(v104)
				v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8917759, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = v106
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			case 11:
				v108 = F_strlen(m, l2)
				mBase = m.M
				v109 = v108 + l2
				v110 = int32(8926746)
				v111 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8926746, 4, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 1))) = uint8(v111)
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8926746, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 0, 4))) = v113
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 52, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(16))), 0, 4))) = v119 + int32(1900)
				v123 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 8)))
				v124 = int64(32)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = base.I64_rotl(v123, v124)
				v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 8))) = base.I64_rotl(v127, v124)
				v131 = int32(4)
				v134 = l3 - v131
				v136 = F_snprintf(m, l2+v131, v134, int32(8728223), v10)
				mBase = m.M
				v139 = m.ExcPending
				if v139 != 0 {
					return int32(0)
				} else {
					v142 = base.B2i32(v136 < v134)
					m.G0 = v10 + int32(80)
					return v142
				}
			default:
				v142 = v6
				m.G0 = v10 + int32(80)
				return v142
			}
		}
	}
}
