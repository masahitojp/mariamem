package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_TLSv1_3_Capable(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))))
	if l0 == int32(0) {
		v12 = int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 800, 4)))
		v12 = v11
	}
	v17 = int32(3)
	return base.B2i32(v12&int32(536870912) == int32(0)) & base.B2i32(v6 == v17) & base.B2i32(base.Ui32(v17) < base.Ui32(v7))
}
func F__Transform_Sha512(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v42 int64
	_ = v42
	var v43 int64
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v58 int32
	_ = v58
	var v61 int64
	_ = v61
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v66 int64
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v74 int64
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v77 int32
	_ = v77
	var v99 int64
	_ = v99
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v124 int64
	_ = v124
	var v138 int64
	_ = v138
	var v139 int64
	_ = v139
	var v153 int64
	_ = v153
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v178 int64
	_ = v178
	var v192 int64
	_ = v192
	var v193 int64
	_ = v193
	var v207 int64
	_ = v207
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v232 int64
	_ = v232
	var v246 int64
	_ = v246
	var v247 int64
	_ = v247
	var v261 int64
	_ = v261
	var v281 int64
	_ = v281
	var v282 int64
	_ = v282
	var v286 int64
	_ = v286
	var v300 int64
	_ = v300
	var v301 int64
	_ = v301
	var v315 int64
	_ = v315
	var v335 int64
	_ = v335
	var v336 int64
	_ = v336
	var v340 int64
	_ = v340
	var v354 int64
	_ = v354
	var v355 int64
	_ = v355
	var v369 int64
	_ = v369
	var v389 int64
	_ = v389
	var v390 int64
	_ = v390
	var v394 int64
	_ = v394
	var v408 int64
	_ = v408
	var v409 int64
	_ = v409
	var v423 int64
	_ = v423
	var v443 int64
	_ = v443
	var v444 int64
	_ = v444
	var v448 int64
	_ = v448
	var v462 int64
	_ = v462
	var v463 int64
	_ = v463
	var v477 int64
	_ = v477
	var v497 int64
	_ = v497
	var v498 int64
	_ = v498
	var v502 int64
	_ = v502
	var v516 int64
	_ = v516
	var v517 int64
	_ = v517
	var v531 int64
	_ = v531
	var v551 int64
	_ = v551
	var v552 int64
	_ = v552
	var v556 int64
	_ = v556
	var v570 int64
	_ = v570
	var v571 int64
	_ = v571
	var v585 int64
	_ = v585
	var v605 int64
	_ = v605
	var v606 int64
	_ = v606
	var v610 int64
	_ = v610
	var v624 int64
	_ = v624
	var v625 int64
	_ = v625
	var v639 int64
	_ = v639
	var v659 int64
	_ = v659
	var v660 int64
	_ = v660
	var v664 int64
	_ = v664
	var v678 int64
	_ = v678
	var v679 int64
	_ = v679
	var v693 int64
	_ = v693
	var v713 int64
	_ = v713
	var v714 int64
	_ = v714
	var v718 int64
	_ = v718
	var v732 int64
	_ = v732
	var v733 int64
	_ = v733
	var v747 int64
	_ = v747
	var v767 int64
	_ = v767
	var v768 int64
	_ = v768
	var v772 int64
	_ = v772
	var v786 int64
	_ = v786
	var v787 int64
	_ = v787
	var v801 int64
	_ = v801
	var v821 int64
	_ = v821
	var v822 int64
	_ = v822
	var v826 int64
	_ = v826
	var v840 int64
	_ = v840
	var v841 int64
	_ = v841
	var v855 int64
	_ = v855
	var v875 int64
	_ = v875
	var v876 int64
	_ = v876
	var v880 int64
	_ = v880
	var v894 int64
	_ = v894
	var v895 int64
	_ = v895
	var v909 int64
	_ = v909
	var v929 int64
	_ = v929
	var v930 int64
	_ = v930
	var v934 int64
	_ = v934
	var v948 int64
	_ = v948
	var v951 int64
	_ = v951
	var v953 int32
	_ = v953
	var v972 int32
	_ = v972
	v2 = int64(0)
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v49 = v44
	v50 = v45
	v51 = v46
	v52 = v47
	v53 = v40
	v54 = v41
	v55 = v42
	v56 = v43
	v58 = int32(0)
	v61 = v2
	v62 = v2
	v63 = v2
	v64 = v2
	v65 = v2
	v66 = v2
	v67 = v2
	v68 = v2
	v69 = v2
	v70 = v2
	v71 = v2
	v72 = v2
	v73 = v2
	v74 = v2
	v75 = v2
	v76 = v2
	v77 = int32(-16)
	for {
		v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989584))), 0, 8)))
		if v58 != 0 {
			v120 = base.I64_rotl(v63, int64(45)) ^ base.I64_rotl(v63, int64(3)) ^ int64(base.Ui64(v63)>>(uint(int64(6))%64)) + v62 + v61 + (base.I64_rotl(v64, int64(63)) ^ base.I64_rotl(v64, int64(56)) ^ int64(base.Ui64(v64)>>(uint(int64(7))%64)))
		} else {
			v119 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
			v120 = v119
		}
		v124 = v120 + (base.I64_rotl(v53, int64(50)) ^ base.I64_rotl(v53, int64(46)) ^ base.I64_rotl(v53, int64(23)) + v99 + ((v54^v55)&v53 ^ v54)) + v56
		v138 = v124 + (base.I64_rotl(v50, int64(36)) ^ base.I64_rotl(v50, int64(30)) ^ base.I64_rotl(v50, int64(25))) + (v52&(v50|v51) | v50&v51)
		v139 = v49 + v124
		v153 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989592))), 0, 8)))
		if v58 != 0 {
			v174 = base.I64_rotl(v66, int64(45)) ^ base.I64_rotl(v66, int64(3)) ^ int64(base.Ui64(v66)>>(uint(int64(6))%64)) + v65 + v64 + (base.I64_rotl(v67, int64(63)) ^ base.I64_rotl(v67, int64(56)) ^ int64(base.Ui64(v67)>>(uint(int64(7))%64)))
		} else {
			v173 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
			v174 = v173
		}
		v178 = v174 + (v139&(v53^v55) ^ v55 + v54 + (base.I64_rotl(v139, int64(50)) ^ base.I64_rotl(v139, int64(46)) ^ base.I64_rotl(v139, int64(23))) + v153)
		v192 = v178 + ((v50|v138)&v51 | v50&v138 + (base.I64_rotl(v138, int64(36)) ^ base.I64_rotl(v138, int64(30)) ^ base.I64_rotl(v138, int64(25))))
		v193 = v52 + v178
		v207 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989600))), 0, 8)))
		if v58 != 0 {
			v228 = v68 + (base.I64_rotl(v120, int64(45)) ^ base.I64_rotl(v120, int64(3)) ^ int64(base.Ui64(v120)>>(uint(int64(6))%64))) + v67 + (base.I64_rotl(v69, int64(63)) ^ base.I64_rotl(v69, int64(56)) ^ int64(base.Ui64(v69)>>(uint(int64(7))%64)))
		} else {
			v227 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
			v228 = v227
		}
		v232 = v228 + (v55 + v207 + (v193&(v53^v139) ^ v53) + (base.I64_rotl(v193, int64(50)) ^ base.I64_rotl(v193, int64(46)) ^ base.I64_rotl(v193, int64(23))))
		v246 = v232 + ((v192|v138)&v50 | v192&v138 + (base.I64_rotl(v192, int64(36)) ^ base.I64_rotl(v192, int64(30)) ^ base.I64_rotl(v192, int64(25))))
		v247 = v51 + v232
		v261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989608))), 0, 8)))
		if v58 != 0 {
			v282 = base.I64_rotl(v174, int64(45)) ^ base.I64_rotl(v174, int64(3)) ^ int64(base.Ui64(v174)>>(uint(int64(6))%64)) + v70 + v69 + (base.I64_rotl(v71, int64(63)) ^ base.I64_rotl(v71, int64(56)) ^ int64(base.Ui64(v71)>>(uint(int64(7))%64)))
		} else {
			v281 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
			v282 = v281
		}
		v286 = v282 + (v53 + v261 + (v247&(v193^v139) ^ v139) + (base.I64_rotl(v247, int64(50)) ^ base.I64_rotl(v247, int64(46)) ^ base.I64_rotl(v247, int64(23))))
		v300 = v286 + ((v192|v246)&v138 | v192&v246 + (base.I64_rotl(v246, int64(36)) ^ base.I64_rotl(v246, int64(30)) ^ base.I64_rotl(v246, int64(25))))
		v301 = v50 + v286
		v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989616))), 0, 8)))
		if v58 != 0 {
			v336 = base.I64_rotl(v228, int64(45)) ^ base.I64_rotl(v228, int64(3)) ^ int64(base.Ui64(v228)>>(uint(int64(6))%64)) + v72 + v71 + (base.I64_rotl(v73, int64(63)) ^ base.I64_rotl(v73, int64(56)) ^ int64(base.Ui64(v73)>>(uint(int64(7))%64)))
		} else {
			v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
			v336 = v335
		}
		v340 = v336 + (v139 + v315 + (v301&(v193^v247) ^ v193) + (base.I64_rotl(v301, int64(50)) ^ base.I64_rotl(v301, int64(46)) ^ base.I64_rotl(v301, int64(23))))
		v354 = v340 + ((v300|v246)&v192 | v300&v246 + (base.I64_rotl(v300, int64(36)) ^ base.I64_rotl(v300, int64(30)) ^ base.I64_rotl(v300, int64(25))))
		v355 = v340 + v138
		v369 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989624))), 0, 8)))
		if v58 != 0 {
			v390 = base.I64_rotl(v282, int64(45)) ^ base.I64_rotl(v282, int64(3)) ^ int64(base.Ui64(v282)>>(uint(int64(6))%64)) + v63 + v73 + (base.I64_rotl(v74, int64(63)) ^ base.I64_rotl(v74, int64(56)) ^ int64(base.Ui64(v74)>>(uint(int64(7))%64)))
		} else {
			v389 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
			v390 = v389
		}
		v394 = v390 + (v193 + v369 + (v355&(v301^v247) ^ v247) + (base.I64_rotl(v355, int64(50)) ^ base.I64_rotl(v355, int64(46)) ^ base.I64_rotl(v355, int64(23))))
		v408 = v394 + ((v354|v300)&v246 | v354&v300 + (base.I64_rotl(v354, int64(36)) ^ base.I64_rotl(v354, int64(30)) ^ base.I64_rotl(v354, int64(25))))
		v409 = v192 + v394
		v423 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989632))), 0, 8)))
		if v58 != 0 {
			v444 = base.I64_rotl(v336, int64(45)) ^ base.I64_rotl(v336, int64(3)) ^ int64(base.Ui64(v336)>>(uint(int64(6))%64)) + v66 + v74 + (base.I64_rotl(v75, int64(63)) ^ base.I64_rotl(v75, int64(56)) ^ int64(base.Ui64(v75)>>(uint(int64(7))%64)))
		} else {
			v443 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
			v444 = v443
		}
		v448 = v444 + (v247 + v423 + (v409&(v301^v355) ^ v301) + (base.I64_rotl(v409, int64(50)) ^ base.I64_rotl(v409, int64(46)) ^ base.I64_rotl(v409, int64(23))))
		v462 = v448 + ((v354|v408)&v300 | v354&v408 + (base.I64_rotl(v408, int64(36)) ^ base.I64_rotl(v408, int64(30)) ^ base.I64_rotl(v408, int64(25))))
		v463 = v246 + v448
		v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989640))), 0, 8)))
		if v58 != 0 {
			v498 = v120 + v75 + (base.I64_rotl(v390, int64(45)) ^ base.I64_rotl(v390, int64(3)) ^ int64(base.Ui64(v390)>>(uint(int64(6))%64))) + (base.I64_rotl(v76, int64(63)) ^ base.I64_rotl(v76, int64(56)) ^ int64(base.Ui64(v76)>>(uint(int64(7))%64)))
		} else {
			v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
			v498 = v497
		}
		v502 = v498 + (v301 + v477 + (v463&(v409^v355) ^ v355) + (base.I64_rotl(v463, int64(50)) ^ base.I64_rotl(v463, int64(46)) ^ base.I64_rotl(v463, int64(23))))
		v516 = v502 + ((v462|v408)&v354 | v462&v408 + (base.I64_rotl(v462, int64(36)) ^ base.I64_rotl(v462, int64(30)) ^ base.I64_rotl(v462, int64(25))))
		v517 = v300 + v502
		v531 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989648))), 0, 8)))
		if v58 != 0 {
			v552 = base.I64_rotl(v444, int64(45)) ^ base.I64_rotl(v444, int64(3)) ^ int64(base.Ui64(v444)>>(uint(int64(6))%64)) + v174 + v76 + (base.I64_rotl(v62, int64(63)) ^ base.I64_rotl(v62, int64(56)) ^ int64(base.Ui64(v62)>>(uint(int64(7))%64)))
		} else {
			v551 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
			v552 = v551
		}
		v556 = v552 + (v355 + v531 + (v517&(v409^v463) ^ v409) + (base.I64_rotl(v517, int64(50)) ^ base.I64_rotl(v517, int64(46)) ^ base.I64_rotl(v517, int64(23))))
		v570 = v556 + ((v462|v516)&v408 | v462&v516 + (base.I64_rotl(v516, int64(36)) ^ base.I64_rotl(v516, int64(30)) ^ base.I64_rotl(v516, int64(25))))
		v571 = v354 + v556
		v585 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989656))), 0, 8)))
		if v58 != 0 {
			v606 = base.I64_rotl(v498, int64(45)) ^ base.I64_rotl(v498, int64(3)) ^ int64(base.Ui64(v498)>>(uint(int64(6))%64)) + v228 + v62 + (base.I64_rotl(v65, int64(63)) ^ base.I64_rotl(v65, int64(56)) ^ int64(base.Ui64(v65)>>(uint(int64(7))%64)))
		} else {
			v605 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
			v606 = v605
		}
		v610 = v606 + (v409 + v585 + (v571&(v517^v463) ^ v463) + (base.I64_rotl(v571, int64(50)) ^ base.I64_rotl(v571, int64(46)) ^ base.I64_rotl(v571, int64(23))))
		v624 = v610 + ((v570|v516)&v462 | v570&v516 + (base.I64_rotl(v570, int64(36)) ^ base.I64_rotl(v570, int64(30)) ^ base.I64_rotl(v570, int64(25))))
		v625 = v610 + v408
		v639 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989664))), 0, 8)))
		if v58 != 0 {
			v660 = base.I64_rotl(v552, int64(45)) ^ base.I64_rotl(v552, int64(3)) ^ int64(base.Ui64(v552)>>(uint(int64(6))%64)) + v282 + v65 + (base.I64_rotl(v68, int64(63)) ^ base.I64_rotl(v68, int64(56)) ^ int64(base.Ui64(v68)>>(uint(int64(7))%64)))
		} else {
			v659 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
			v660 = v659
		}
		v664 = v660 + (v463 + v639 + (v625&(v517^v571) ^ v517) + (base.I64_rotl(v625, int64(50)) ^ base.I64_rotl(v625, int64(46)) ^ base.I64_rotl(v625, int64(23))))
		v678 = v664 + ((v624|v570)&v516 | v624&v570 + (base.I64_rotl(v624, int64(36)) ^ base.I64_rotl(v624, int64(30)) ^ base.I64_rotl(v624, int64(25))))
		v679 = v462 + v664
		v693 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989672))), 0, 8)))
		if v58 != 0 {
			v714 = base.I64_rotl(v606, int64(45)) ^ base.I64_rotl(v606, int64(3)) ^ int64(base.Ui64(v606)>>(uint(int64(6))%64)) + v336 + v68 + (base.I64_rotl(v70, int64(63)) ^ base.I64_rotl(v70, int64(56)) ^ int64(base.Ui64(v70)>>(uint(int64(7))%64)))
		} else {
			v713 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
			v714 = v713
		}
		v718 = v714 + (v517 + v693 + (v679&(v625^v571) ^ v571) + (base.I64_rotl(v679, int64(50)) ^ base.I64_rotl(v679, int64(46)) ^ base.I64_rotl(v679, int64(23))))
		v732 = v718 + ((v624|v678)&v570 | v624&v678 + (base.I64_rotl(v678, int64(36)) ^ base.I64_rotl(v678, int64(30)) ^ base.I64_rotl(v678, int64(25))))
		v733 = v718 + v516
		v747 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989680))), 0, 8)))
		if v58 != 0 {
			v768 = base.I64_rotl(v660, int64(45)) ^ base.I64_rotl(v660, int64(3)) ^ int64(base.Ui64(v660)>>(uint(int64(6))%64)) + v390 + v70 + (base.I64_rotl(v72, int64(63)) ^ base.I64_rotl(v72, int64(56)) ^ int64(base.Ui64(v72)>>(uint(int64(7))%64)))
		} else {
			v767 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
			v768 = v767
		}
		v772 = v768 + (v571 + v747 + (v733&(v625^v679) ^ v625) + (base.I64_rotl(v733, int64(50)) ^ base.I64_rotl(v733, int64(46)) ^ base.I64_rotl(v733, int64(23))))
		v786 = v772 + ((v732|v678)&v624 | v732&v678 + (base.I64_rotl(v732, int64(36)) ^ base.I64_rotl(v732, int64(30)) ^ base.I64_rotl(v732, int64(25))))
		v787 = v570 + v772
		v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989688))), 0, 8)))
		if v58 != 0 {
			v822 = base.I64_rotl(v714, int64(45)) ^ base.I64_rotl(v714, int64(3)) ^ int64(base.Ui64(v714)>>(uint(int64(6))%64)) + v444 + v72 + (base.I64_rotl(v63, int64(63)) ^ base.I64_rotl(v63, int64(56)) ^ int64(base.Ui64(v63)>>(uint(int64(7))%64)))
		} else {
			v821 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
			v822 = v821
		}
		v826 = v822 + (v625 + v801 + (v787&(v679^v733) ^ v679) + (base.I64_rotl(v787, int64(50)) ^ base.I64_rotl(v787, int64(46)) ^ base.I64_rotl(v787, int64(23))))
		v840 = v826 + ((v786|v732)&v678 | v786&v732 + (base.I64_rotl(v786, int64(36)) ^ base.I64_rotl(v786, int64(30)) ^ base.I64_rotl(v786, int64(25))))
		v841 = v624 + v826
		v855 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989696))), 0, 8)))
		if v58 != 0 {
			v876 = base.I64_rotl(v768, int64(45)) ^ base.I64_rotl(v768, int64(3)) ^ int64(base.Ui64(v768)>>(uint(int64(6))%64)) + v498 + v63 + (base.I64_rotl(v66, int64(63)) ^ base.I64_rotl(v66, int64(56)) ^ int64(base.Ui64(v66)>>(uint(int64(7))%64)))
		} else {
			v875 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
			v876 = v875
		}
		v880 = v876 + (v679 + v855 + (v841&(v787^v733) ^ v733) + (base.I64_rotl(v841, int64(50)) ^ base.I64_rotl(v841, int64(46)) ^ base.I64_rotl(v841, int64(23))))
		v894 = v880 + ((v786|v840)&v732 | v786&v840 + (base.I64_rotl(v840, int64(36)) ^ base.I64_rotl(v840, int64(30)) ^ base.I64_rotl(v840, int64(25))))
		v895 = v880 + v678
		v909 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(15989704))), 0, 8)))
		if v58 != 0 {
			v930 = base.I64_rotl(v822, int64(45)) ^ base.I64_rotl(v822, int64(3)) ^ int64(base.Ui64(v822)>>(uint(int64(6))%64)) + v552 + v66 + (base.I64_rotl(v120, int64(63)) ^ base.I64_rotl(v120, int64(56)) ^ int64(base.Ui64(v120)>>(uint(int64(7))%64)))
		} else {
			v929 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
			v930 = v929
		}
		v934 = v930 + (v733 + v909 + (v895&(v841^v787) ^ v787) + (base.I64_rotl(v895, int64(50)) ^ base.I64_rotl(v895, int64(46)) ^ base.I64_rotl(v895, int64(23))))
		v948 = v934 + ((v894|v840)&v786 | v894&v840 + (base.I64_rotl(v894, int64(36)) ^ base.I64_rotl(v894, int64(30)) ^ base.I64_rotl(v894, int64(25))))
		v951 = v732 + v934
		v953 = v77 + int32(16)
		if base.Ui32(v953) < base.Ui32(int32(64)) {
			v49 = v786
			v50 = v948
			v51 = v894
			v52 = v840
			v53 = v951
			v54 = v841
			v55 = v895
			v56 = v787
			v58 = v58 + int32(128)
			v61 = v120
			v62 = v606
			v63 = v876
			v64 = v174
			v65 = v660
			v66 = v930
			v67 = v228
			v68 = v714
			v69 = v282
			v70 = v768
			v71 = v336
			v72 = v822
			v73 = v390
			v74 = v444
			v75 = v498
			v76 = v552
			v77 = v953
			continue
		} else {
			break
		}
		break
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8))) = v787 + v43
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8))) = v841 + v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8))) = v895 + v42
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v951 + v40
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8))) = v786 + v44
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = v840 + v47
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v894 + v46
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v948 + v45
	v972 = base.AtomicFence(m)
	return
}
func F___timedwait(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	v4 = m.G0
	v6 = v4 - int32(32)
	m.G0 = v6
	v8 = int32(1)
	v10 = v6 + int32(12)
	v14 = m.G1
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4)))
	if v10 != 0 {
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v18
	} else {
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 36, 1))) = uint8(v8)
	v25 = int32(0)
	v27 = F___wasilibc_futex_wait_wasix(m, l0, l1, int64(-1))
	mBase = m.M
	v28 = v25 - v27
	if v27&int32(-17) == int32(-27) {
		v34 = v28
	} else {
		v34 = v25
	}
	if v27 != int32(-73) {
		v37 = v34
	} else {
		v37 = v28
	}
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 12, 4)))
	if base.Ui32(v38) <= base.Ui32(int32(2)) {
		v43 = m.G1
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43+int32(4))), 0, 4)))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 36, 1))) = uint8(v38)
	} else {
	}
	m.G0 = v6 + int32(32)
	return v37
}
func F_test_if_hard_path(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	v2 = int32(0)
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18893928, 0, 4)))
	if v7 != 0 {
		if v5 != int32(126) {
			v28 = v5
			v32 = base.B2i32(v28 == int32(47))
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
			if v11 != int32(47) {
				v28 = int32(126)
				v32 = base.B2i32(v28 == int32(47))
			} else {
				if l0 == v7 {
					v32 = v2
				} else {
					v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 1))))
					if v15 != int32(126) {
						v28 = v15
						v32 = base.B2i32(v28 == int32(47))
					} else {
						v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 1, 1))))
						if v19 != int32(47) {
							v28 = int32(126)
							v32 = base.B2i32(v28 == int32(47))
						} else {
							v32 = v2
						}
					}
				}
			}
		}
	} else {
		if v5 != int32(126) {
			v28 = v5
			v32 = base.B2i32(v28 == int32(47))
		} else {
			v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
			if v25 == int32(47) {
				v32 = v2
			} else {
				v28 = int32(126)
				v32 = base.B2i32(v28 == int32(47))
			}
		}
	}
	return v32
}
