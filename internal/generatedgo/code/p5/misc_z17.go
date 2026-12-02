package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__Z17append_table_nameP3THDP6StringRK25st_mysql_const_lex_stringS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v7 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v5, v6)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
		if v9 != 0 {
			v12 = F__ZN6String6appendEPKcm(m, l1, int32(8799994), int32(1))
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
				v16 = F__Z17append_identifierP3THDP6StringPKcm(m, l0, l1, v14, v15)
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					return
				} else {
					return
				}
			}
		} else {
			return
		}
	}
}
func F__Z17get_partition_setPK5TABLEPhjPK12st_key_rangeP13part_id_range(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v37 int32
	_ = v37
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int64
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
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
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v107 int32
	_ = v107
	var v113 int64
	_ = v113
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v148 int32
	_ = v148
	var v151 int64
	_ = v151
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v167 int64
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v254 int32
	_ = v254
	var v260 int32
	_ = v260
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v323 int32
	_ = v323
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v331 int32
	_ = v331
	var v336 int32
	_ = v336
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v377 int32
	_ = v377
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v430 int32
	_ = v430
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v450 int32
	_ = v450
	var v451 int32
	_ = v451
	var v464 int32
	_ = v464
	var v470 int64
	_ = v470
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v521 int32
	_ = v521
	var v528 int32
	_ = v528
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v540 int32
	_ = v540
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v574 int32
	_ = v574
	var v578 int32
	_ = v578
	var v581 int32
	_ = v581
	var v591 int32
	_ = v591
	var v592 int32
	_ = v592
	var v600 int32
	_ = v600
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v621 int32
	_ = v621
	var v622 int32
	_ = v622
	var v627 int32
	_ = v627
	var v629 int32
	_ = v629
	var v637 int32
	_ = v637
	var v651 int32
	_ = v651
	var v654 int32
	_ = v654
	var v660 int32
	_ = v660
	var v661 int32
	_ = v661
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v678 int32
	_ = v678
	var v683 int32
	_ = v683
	var v688 int32
	_ = v688
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v712 int32
	_ = v712
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v738 int32
	_ = v738
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v745 int32
	_ = v745
	var v746 int32
	_ = v746
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v759 int32
	_ = v759
	var v760 int32
	_ = v760
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v775 int32
	_ = v775
	var v789 int32
	_ = v789
	var v792 int32
	_ = v792
	var v798 int32
	_ = v798
	var v799 int32
	_ = v799
	var v806 int32
	_ = v806
	var v814 int32
	_ = v814
	var v815 int32
	_ = v815
	var v821 int32
	_ = v821
	var v823 int32
	_ = v823
	var v829 int32
	_ = v829
	var v830 int32
	_ = v830
	var v832 int32
	_ = v832
	var v837 int32
	_ = v837
	var v838 int32
	_ = v838
	var v844 int32
	_ = v844
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v858 int32
	_ = v858
	var v868 int32
	_ = v868
	var v869 int32
	_ = v869
	var v877 int32
	_ = v877
	var v878 int32
	_ = v878
	var v879 int32
	_ = v879
	var v884 int32
	_ = v884
	var v885 int32
	_ = v885
	var v891 int32
	_ = v891
	var v892 int32
	_ = v892
	var v898 int32
	_ = v898
	var v899 int32
	_ = v899
	var v904 int32
	_ = v904
	var v906 int32
	_ = v906
	var v914 int32
	_ = v914
	var v928 int32
	_ = v928
	var v931 int32
	_ = v931
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v945 int32
	_ = v945
	var v960 int32
	_ = v960
	var v961 int32
	_ = v961
	var v963 int32
	_ = v963
	var v970 int32
	_ = v970
	var v973 int32
	_ = v973
	var v979 int32
	_ = v979
	var v985 int64
	_ = v985
	var v996 int32
	_ = v996
	var v998 int32
	_ = v998
	v6 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(16)
	m.G0 = v17
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 332, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 320, 4)))
	if v22 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v23 = v20
	goto L3
L2:
	;
	v23 = int32(1)
	goto L3
L3:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 328, 4)))
	v25 = v23 * v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v25 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v25
	if base.Ui32(int32(63)) < base.Ui32(l2) {
		v814 = v6
		v815 = v6
		goto L5
	} else {
		goto L6
	}
L4:
	;
	m.G0 = v17 + int32(16)
	return
L5:
	;
	v821 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
	v823 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 4, 4)))
	if base.B2i32(v25 == v821)&base.B2i32(v25 == v823) == int32(0) {
		goto L153
	} else {
		goto L154
	}
L6:
	;
	if l3 == int32(0) {
		v814 = v6
		v815 = v6
		goto L5
	} else {
		goto L7
	}
L7:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 4)))
	if v37 != 0 {
		v814 = v6
		v815 = v6
		goto L5
	} else {
		goto L8
	}
L8:
	;
	v40 = int64(1) << (uint(base.I64_extend_i32_u(l2)) % 64)
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 304, 8)))
	if v40&v41 == int64(0) {
		v814 = v6
		v815 = v6
		goto L5
	} else {
		goto L9
	}
L9:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v49 = v46 + l2*int32(120)
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
	if v45 == v50 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 280, 8)))
	if v52&v40 != int64(0) {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	if v45 <= int32(0) {
		v814 = v49
		v815 = v6
		goto L5
	} else {
		goto L49
	}
L13:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	F__Z11key_restorePhPKhP6st_keyj(m, l1, v58, v49, v45)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L16
	} else {
		goto L17
	}
L14:
	;
	goto L15
L15:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 320, 4)))
	if v148 == int32(0) {
		v814 = v49
		v815 = v6
		goto L5
	} else {
		goto L40
	}
L16:
	;
	return
L17:
	;
	if l1 == v57 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v81
	if v79 == int32(0) {
		goto L29
	} else {
		goto L30
	}
L19:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 64, 4)))
	v65 = m.T0[v64].(func(*base.Module, int32, int32, int32) int32)(m, v56, l4, v17+int32(8))
	mBase = m.M
	v66 = m.ExcPending
	if v66 != 0 {
		goto L16
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 272, 4)))
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 104, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v68, l1, v57)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L16
	} else {
		goto L23
	}
L22:
	;
	v79 = v65
	goto L18
L23:
	;
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 64, 4)))
	v74 = m.T0[v73].(func(*base.Module, int32, int32, int32) int32)(m, v56, l4, v17+int32(8))
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L16
	} else {
		goto L24
	}
L24:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 272, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v68, v57, l1)
	mBase = m.M
	v78 = m.ExcPending
	if v78 != 0 {
		goto L16
	} else {
		goto L25
	}
L25:
	;
	v79 = v74
	goto L18
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v124
	goto L4
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v81 + int32(1)
	goto L4
L28:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v98 = v90
	v101 = int32(-1)
	goto L33
L29:
	;
	v90 = v81
	goto L28
L30:
	;
	goto L31
L31:
	;
	v86 = v81 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v86
	if v81 != int32(-1) {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v90 = v86
	goto L28
L33:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 168, 4)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107+int32(base.Ui32(v98)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v113)>>(uint(base.I64_extend_i32_u(v98))%64))&int64(1) == int64(0) {
		v124 = v101
		goto L35
	} else {
		goto L36
	}
L34:
	;
	if v124 != int32(-1) {
		goto L26
	} else {
		goto L39
	}
L35:
	;
	v126 = v98 + int32(1)
	if base.Ui32(v126) <= base.Ui32(v81) {
		v98 = v126
		v101 = v124
		goto L33
	} else {
		goto L38
	}
L36:
	;
	if v101 != int32(-1) {
		v124 = v98
		goto L35
	} else {
		goto L37
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v98
	v124 = v98
	goto L35
L38:
	;
	goto L34
L39:
	;
	goto L27
L40:
	;
	v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 296, 8)))
	if v151&v40 != int64(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v162 = F__ZL24get_sub_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m, v157, v158, l1, v49, v159, v45, v17+int32(4))
	mBase = m.M
	v163 = m.ExcPending
	if v163 != 0 {
		goto L16
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v167 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 288, 8)))
	if v167&v40 == int64(0) {
		v814 = v49
		v815 = v6
		goto L5
	} else {
		goto L46
	}
L44:
	;
	if v162 == int32(0) {
		v814 = v49
		v815 = v6
		goto L5
	} else {
		goto L45
	}
L45:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v25
	goto L4
L46:
	;
	v171 = F__Z20get_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m, l0, l1, v49, l3, v17)
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L16
	} else {
		goto L47
	}
L47:
	;
	if v171 == int32(0) {
		v814 = v49
		v815 = v6
		goto L5
	} else {
		goto L48
	}
L48:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v25
	goto L4
L49:
	;
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(72))), 0, 4)))
	v189 = v180
	v190 = v45
	v193 = v6
	goto L50
L50:
	;
	v197 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(27))), 0, 1))))
	v200 = v190 - base.B2i32(v197 != int32(0))
	v203 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(26))), 0, 1))))
	if v203 == int32(19) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v243 = int32(0)
	if v241 == v243 {
		v814 = v49
		v815 = v243
		goto L5
	} else {
		goto L65
	}
L52:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 144, 4)))
	v211 = v200 - base.B2i32(v207 != int32(0))
	goto L54
L53:
	;
	v211 = v200
	goto L54
L54:
	;
	v216 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(24))), 0, 1))))
	if v216&int32(40) != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v219 = v211 - int32(2)
	goto L57
L56:
	;
	v219 = v211
	goto L57
L57:
	;
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189+int32(12))), 0, 4)))
	if base.Ui32(v222) <= base.Ui32(v219) {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v224 = v219 - v222
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 0, 4)))
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 96, 4)))
	if v226&int32(524288) != 0 {
		goto L61
	} else {
		goto L62
	}
L59:
	;
	v241 = v193
	goto L60
L60:
	;
	goto L51
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 96, 4))) = v226 | int32(262144)
	v233 = int32(1)
	goto L63
L62:
	;
	v233 = v193
	goto L63
L63:
	;
	if int32(0) < v224 {
		v189 = v189 + int32(28)
		v190 = v224
		v193 = v233
		goto L50
	} else {
		goto L64
	}
L64:
	;
	v241 = v233
	goto L60
L65:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 104, 4)))
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v246)), 0, 4)))
	if v247 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L66:
	;
	v705 = F__Z20get_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m, l0, l1, v49, l3, v17)
	mBase = m.M
	v706 = m.ExcPending
	if v706 != 0 {
		goto L16
	} else {
		goto L140
	}
L67:
	;
	v671 = v540
	v678 = v539 + int32(4)
	goto L136
L68:
	;
	v561 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(36))), 0, 4)))
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v567 = F__ZL24get_sub_part_id_from_keyPK5TABLEPhP6st_keyPK12st_key_rangePj(m, v561, v562, l1, v49, v563, v564, v17+int32(4))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L16
	} else {
		goto L123
	}
L69:
	;
	v521 = v277
	v528 = v276 + int32(4)
	goto L116
L70:
	;
	v296 = m.G0
	v298 = v296 - int32(16)
	m.G0 = v298
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	F__Z11key_restorePhPKhP6st_keyj(m, l1, v302, v49, v303)
	mBase = m.M
	v305 = m.ExcPending
	if v305 != 0 {
		goto L16
	} else {
		goto L80
	}
L71:
	;
	v254 = v246 + int32(4)
	v260 = v247
	goto L72
L72:
	;
	v266 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v260)), 98, 1))))
	if v266&int32(4) != 0 {
		goto L74
	} else {
		goto L75
	}
L73:
	;
	v272 = int32(1)
	v273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 320, 4)))
	if v273 == int32(0) {
		v814 = v49
		v815 = v272
		goto L5
	} else {
		goto L78
	}
L74:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	if v269 != 0 {
		v254 = v254 + int32(4)
		v260 = v269
		goto L72
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	goto L73
L77:
	;
	goto L70
L78:
	;
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 92, 4)))
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4)))
	if v277 == int32(0) {
		goto L68
	} else {
		goto L79
	}
L79:
	;
	goto L69
L80:
	;
	if l1 == v301 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v326
	if v324 != 0 {
		goto L89
	} else {
		goto L90
	}
L82:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 64, 4)))
	v310 = m.T0[v309].(func(*base.Module, int32, int32, int32) int32)(m, v300, l4, v298+int32(8))
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L16
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 272, 4)))
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 104, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v313, l1, v301)
	mBase = m.M
	v315 = m.ExcPending
	if v315 != 0 {
		goto L16
	} else {
		goto L86
	}
L85:
	;
	v324 = v310
	goto L81
L86:
	;
	v318 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 64, 4)))
	v319 = m.T0[v318].(func(*base.Module, int32, int32, int32) int32)(m, v300, l4, v298+int32(8))
	mBase = m.M
	v320 = m.ExcPending
	if v320 != 0 {
		goto L16
	} else {
		goto L87
	}
L87:
	;
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 272, 4)))
	F__ZN5TABLE11move_fieldsEPP5FieldPKhS4_(m, v313, v301, l1)
	mBase = m.M
	v323 = m.ExcPending
	if v323 != 0 {
		goto L16
	} else {
		goto L88
	}
L88:
	;
	v324 = v319
	goto L81
L89:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v326 + int32(1)
	goto L91
L90:
	;
	goto L91
L91:
	;
	v331 = int32(16)
	m.G0 = v298 + v331
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+v331)), 0, 4)))
	if v336 == int32(0) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if base.Ui32(v445) <= base.Ui32(v446) {
		goto L106
	} else {
		goto L107
	}
L93:
	;
	v340 = v336 & int32(3)
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(72))), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v336) {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v353 = v343
	v354 = v336 & int32(-4)
	goto L97
L95:
	;
	v399 = v343
	goto L96
L96:
	;
	v413 = v399
	v416 = v340
	goto L101
L97:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 0, 4)))
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 96, 4)))
	v364 = int32(-262145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362)), 96, 4))) = v363 & v364
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(28))), 0, 4)))
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v369)), 96, 4))) = v370 & v364
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(56))), 0, 4)))
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 96, 4))) = v377 & v364
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353+int32(84))), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 96, 4))) = v384 & v364
	v389 = v353 + int32(112)
	v391 = v354 - int32(4)
	if v391 != 0 {
		v353 = v389
		v354 = v391
		goto L97
	} else {
		goto L99
	}
L98:
	;
	if v340 == int32(0) {
		goto L92
	} else {
		goto L100
	}
L99:
	;
	goto L98
L100:
	;
	v399 = v389
	goto L96
L101:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v413)), 0, 4)))
	v423 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 96, 4))) = v423 & int32(-262145)
	v430 = v416 - int32(1)
	if v430 != 0 {
		v413 = v413 + int32(28)
		v416 = v430
		goto L101
	} else {
		goto L103
	}
L102:
	;
	goto L92
L103:
	;
	goto L102
L104:
	;
	goto L4
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v480
	goto L104
L106:
	;
	v448 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v450 = int32(-1)
	v451 = v445
	goto L109
L107:
	;
	goto L108
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v446 + int32(1)
	goto L104
L109:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v448)), 168, 4)))
	v470 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464+int32(base.Ui32(v451)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v470)>>(uint(base.I64_extend_i32_u(v451))%64))&int64(1) == int64(0) {
		v480 = v450
		goto L111
	} else {
		goto L112
	}
L110:
	;
	if v480 != int32(-1) {
		goto L105
	} else {
		goto L115
	}
L111:
	;
	v483 = v451 + int32(1)
	if base.Ui32(v483) <= base.Ui32(v446) {
		v450 = v480
		v451 = v483
		goto L109
	} else {
		goto L114
	}
L112:
	;
	if v450 != int32(-1) {
		v480 = v451
		goto L111
	} else {
		goto L113
	}
L113:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v451
	v480 = v451
	goto L111
L114:
	;
	goto L110
L115:
	;
	goto L108
L116:
	;
	v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 98, 1))))
	if v533&int32(4) != 0 {
		goto L118
	} else {
		goto L119
	}
L117:
	;
	v539 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 88, 4)))
	v540 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v539)), 0, 4)))
	if v540 == int32(0) {
		goto L66
	} else {
		goto L122
	}
L118:
	;
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528)), 0, 4)))
	if v536 != 0 {
		v521 = v536
		v528 = v528 + int32(4)
		goto L116
	} else {
		goto L121
	}
L119:
	;
	goto L120
L120:
	;
	goto L117
L121:
	;
	goto L68
L122:
	;
	goto L67
L123:
	;
	if v567 == int32(0) {
		v814 = v49
		v815 = v272
		goto L5
	} else {
		goto L124
	}
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v25
	v574 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(16))), 0, 4)))
	if v574 == int32(0) {
		goto L4
	} else {
		goto L125
	}
L125:
	;
	v578 = v574 & int32(3)
	v581 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(72))), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v574) {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	v591 = v581
	v592 = v574 & int32(-4)
	goto L129
L127:
	;
	v637 = v581
	goto L128
L128:
	;
	v651 = v637
	v654 = v578
	goto L133
L129:
	;
	v600 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591)), 0, 4)))
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 96, 4)))
	v602 = int32(-262145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v600)), 96, 4))) = v601 & v602
	v607 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591+int32(28))), 0, 4)))
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v607)), 96, 4))) = v608 & v602
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591+int32(56))), 0, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614)), 96, 4))) = v615 & v602
	v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v591+int32(84))), 0, 4)))
	v622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 96, 4))) = v622 & v602
	v627 = v591 + int32(112)
	v629 = v592 - int32(4)
	if v629 != 0 {
		v591 = v627
		v592 = v629
		goto L129
	} else {
		goto L131
	}
L130:
	;
	if v578 == int32(0) {
		goto L4
	} else {
		goto L132
	}
L131:
	;
	goto L130
L132:
	;
	v637 = v627
	goto L128
L133:
	;
	v660 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v651)), 0, 4)))
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 96, 4))) = v661 & int32(-262145)
	v668 = v654 - int32(1)
	if v668 != 0 {
		v651 = v651 + int32(28)
		v654 = v668
		goto L133
	} else {
		goto L135
	}
L134:
	;
	goto L4
L135:
	;
	goto L134
L136:
	;
	v683 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v671)), 98, 1))))
	if v683&int32(4) == int32(0) {
		v814 = v49
		v815 = v272
		goto L5
	} else {
		goto L138
	}
L137:
	;
	goto L66
L138:
	;
	v688 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678)), 0, 4)))
	if v688 != 0 {
		v671 = v688
		v678 = v678 + int32(4)
		goto L136
	} else {
		goto L139
	}
L139:
	;
	goto L137
L140:
	;
	if v705 == int32(0) {
		v814 = v49
		v815 = v272
		goto L5
	} else {
		goto L141
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v25
	v712 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(16))), 0, 4)))
	if v712 == int32(0) {
		goto L4
	} else {
		goto L142
	}
L142:
	;
	v716 = v712 & int32(3)
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(72))), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v712) {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v729 = v719
	v730 = v712 & int32(-4)
	goto L146
L144:
	;
	v775 = v719
	goto L145
L145:
	;
	v789 = v775
	v792 = v716
	goto L150
L146:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729)), 0, 4)))
	v739 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 96, 4)))
	v740 = int32(-262145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 96, 4))) = v739 & v740
	v745 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(28))), 0, 4)))
	v746 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v745)), 96, 4))) = v746 & v740
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(56))), 0, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 96, 4))) = v753 & v740
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v729+int32(84))), 0, 4)))
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v759)), 96, 4))) = v760 & v740
	v765 = v729 + int32(112)
	v767 = v730 - int32(4)
	if v767 != 0 {
		v729 = v765
		v730 = v767
		goto L146
	} else {
		goto L148
	}
L147:
	;
	if v716 == int32(0) {
		goto L4
	} else {
		goto L149
	}
L148:
	;
	goto L147
L149:
	;
	v775 = v765
	goto L145
L150:
	;
	v798 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789)), 0, 4)))
	v799 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v798)), 96, 4))) = v799 & int32(-262145)
	v806 = v792 - int32(1)
	if v806 != 0 {
		v789 = v789 + int32(28)
		v792 = v806
		goto L150
	} else {
		goto L152
	}
L151:
	;
	goto L4
L152:
	;
	goto L151
L153:
	;
	if v821 != v25 {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	goto L155
L155:
	;
	if v815 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v844
	goto L155
L157:
	;
	v829 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 332, 4)))
	v830 = v829 * v821
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v830
	v832 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 332, 4)))
	v844 = v830 + v832 - int32(1)
	goto L156
L158:
	;
	goto L159
L159:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v823
	v837 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 332, 4)))
	v838 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 328, 4)))
	v844 = v837*(v838-int32(1)) + v823
	goto L156
L160:
	;
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4)))
	v961 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4)))
	if base.Ui32(v960) <= base.Ui32(v961) {
		goto L174
	} else {
		goto L175
	}
L161:
	;
	v851 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814+int32(16))), 0, 4)))
	if v851 == int32(0) {
		goto L160
	} else {
		goto L162
	}
L162:
	;
	v855 = v851 & int32(3)
	v858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v814+int32(72))), 0, 4)))
	if base.Ui32(int32(4)) <= base.Ui32(v851) {
		goto L163
	} else {
		goto L164
	}
L163:
	;
	v868 = v858
	v869 = v851 & int32(-4)
	goto L166
L164:
	;
	v914 = v858
	goto L165
L165:
	;
	v928 = v914
	v931 = v855
	goto L170
L166:
	;
	v877 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868)), 0, 4)))
	v878 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 96, 4)))
	v879 = int32(-262145)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v877)), 96, 4))) = v878 & v879
	v884 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868+int32(28))), 0, 4)))
	v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v884)), 96, 4))) = v885 & v879
	v891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868+int32(56))), 0, 4)))
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v891)), 96, 4))) = v892 & v879
	v898 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v868+int32(84))), 0, 4)))
	v899 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v898)), 96, 4))) = v899 & v879
	v904 = v868 + int32(112)
	v906 = v869 - int32(4)
	if v906 != 0 {
		v868 = v904
		v869 = v906
		goto L166
	} else {
		goto L168
	}
L167:
	;
	if v855 == int32(0) {
		goto L160
	} else {
		goto L169
	}
L168:
	;
	goto L167
L169:
	;
	v914 = v904
	goto L165
L170:
	;
	v937 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v928)), 0, 4)))
	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 96, 4))) = v938 & int32(-262145)
	v945 = v931 - int32(1)
	if v945 != 0 {
		v928 = v928 + int32(28)
		v931 = v945
		goto L170
	} else {
		goto L172
	}
L171:
	;
	goto L160
L172:
	;
	goto L171
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v996
	goto L4
L174:
	;
	v963 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 660, 4)))
	v970 = v960
	v973 = int32(-1)
	goto L177
L175:
	;
	goto L176
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v961 + int32(1)
	goto L4
L177:
	;
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v963)), 168, 4)))
	v985 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v979+int32(base.Ui32(v970)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v985)>>(uint(base.I64_extend_i32_u(v970))%64))&int64(1) == int64(0) {
		v996 = v973
		goto L179
	} else {
		goto L180
	}
L178:
	;
	if v996 != int32(-1) {
		goto L173
	} else {
		goto L183
	}
L179:
	;
	v998 = v970 + int32(1)
	if base.Ui32(v998) <= base.Ui32(v961) {
		v970 = v998
		v973 = v996
		goto L177
	} else {
		goto L182
	}
L180:
	;
	if v973 != int32(-1) {
		v996 = v970
		goto L179
	} else {
		goto L181
	}
L181:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v970
	v996 = v970
	goto L179
L182:
	;
	goto L178
L183:
	;
	goto L176
}
func F__Z17recv_recover_pageP11fil_space_tP10buf_page_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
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
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v95 int64
	_ = v95
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int64
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v120 int32
	_ = v120
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v175 int32
	_ = v175
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v212 int64
	_ = v212
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v217 int32
	_ = v217
	var v219 int32
	_ = v219
	var v222 int64
	_ = v222
	var v239 int32
	_ = v239
	var v245 int64
	_ = v245
	var v254 int64
	_ = v254
	var v257 int32
	_ = v257
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v272 int32
	_ = v272
	var v273 int64
	_ = v273
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v288 int32
	_ = v288
	var v297 int32
	_ = v297
	v11 = m.G0
	v13 = v11 - int32(720)
	m.G0 = v13
	v15 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 688, 4))) = v15
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 12, 4))) = v15
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = v13 + int32(32)
	v30 = v13 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 4))) = v30
	v33 = v13 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = v30
	v37 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 688, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 160, 4))) = v37
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 2))) = uint16(v37)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v37
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 712, 4))) = v37
	v54 = v13 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 176, 4))) = v54
	v57 = v13 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 168, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 164, 4))) = v57
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 172, 4))) = v54
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6, 1))))
	v63 = v61 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6, 1))) = uint8(v63)
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6, 1))))
	v67 = v65 | int32(3)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 6, 1))) = uint8(v67)
	v69 = m.G1
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69+int32(4))), 0, 4)))
	atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l1, int32(164), 4))), uint32(v72))
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v75 + int32(1)
	v81 = base.AtomicRmwSub32(m, l1, int32(180), int32(1073741823))
	F__ZN5mtr_t9memo_pushEP11buf_block_t15mtr_memo_type_t(m, v13, l1, int32(2))
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		v272 = int32(m.ExcTag)
		v273 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v13
		F__ZN5mtr_tD2Ev(m, v13)
		mBase = m.M
		v279 = m.ExcPending
		if v279 != 0 {
		} else {
			{
				m.ExcTag = uint32(v272)
				m.ExcVals[0] = uint64(v273)
				m.ExcPending = 1
			}
		}
		return int32(0)
	} else {
		v86 = F___pthread_mutex_lock(m, int32(18737152))
		mBase = m.M
		v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18737183, 0, 1))))
		if v88 != int32(1) {
			v187 = F___pthread_mutex_unlock(m, int32(18737152))
			mBase = m.M
			F__ZN5mtr_t6commitEv(m, v13)
			mBase = m.M
			v190 = m.ExcPending
			if v190 != 0 {
				v272 = int32(m.ExcTag)
				v273 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v13
				F__ZN5mtr_tD2Ev(m, v13)
				mBase = m.M
				v279 = m.ExcPending
				if v279 != 0 {
				} else {
					{
						m.ExcTag = uint32(v272)
						m.ExcVals[0] = uint64(v273)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				v288 = int32(1)
				F__ZN5mtr_tD2Ev(m, v13)
				mBase = m.M
				v297 = m.ExcPending
				if v297 != 0 {
					return int32(0)
				} else {
					m.G0 = v13 + int32(720)
					return v288
				}
			}
		} else {
			v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737244, 0, 4)))
			if v92 == int32(0) {
				v187 = F___pthread_mutex_unlock(m, int32(18737152))
				mBase = m.M
				F__ZN5mtr_t6commitEv(m, v13)
				mBase = m.M
				v190 = m.ExcPending
				if v190 != 0 {
					v272 = int32(m.ExcTag)
					v273 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v13
					F__ZN5mtr_tD2Ev(m, v13)
					mBase = m.M
					v279 = m.ExcPending
					if v279 != 0 {
					} else {
						{
							m.ExcTag = uint32(v272)
							m.ExcVals[0] = uint64(v273)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					v288 = int32(1)
					F__ZN5mtr_tD2Ev(m, v13)
					mBase = m.M
					v297 = m.ExcPending
					if v297 != 0 {
						return int32(0)
					} else {
						m.G0 = v13 + int32(720)
						return v288
					}
				}
			} else {
				v95 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v99 = v92
				v100 = int32(18737244)
				for {
					v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 16, 8)))
					v108 = base.B2i32(base.Ui64(v107) < base.Ui64(v95))
					if base.Ui64(v107) < base.Ui64(v95) {
						v109 = v100
					} else {
						v109 = v99
					}
					if base.Ui64(v107) < base.Ui64(v95) {
						v112 = int32(4)
					} else {
						v112 = int32(0)
					}
					v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99+v112)), 0, 4)))
					if v114 != 0 {
						v99 = v114
						v100 = v109
						continue
					} else {
						break
					}
					break
				}
				if v109 == int32(18737244) {
					v187 = F___pthread_mutex_unlock(m, int32(18737152))
					mBase = m.M
					F__ZN5mtr_t6commitEv(m, v13)
					mBase = m.M
					v190 = m.ExcPending
					if v190 != 0 {
						v272 = int32(m.ExcTag)
						v273 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v13
						F__ZN5mtr_tD2Ev(m, v13)
						mBase = m.M
						v279 = m.ExcPending
						if v279 != 0 {
						} else {
							{
								m.ExcTag = uint32(v272)
								m.ExcVals[0] = uint64(v273)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						v288 = int32(1)
						F__ZN5mtr_tD2Ev(m, v13)
						mBase = m.M
						v297 = m.ExcPending
						if v297 != 0 {
							return int32(0)
						} else {
							m.G0 = v13 + int32(720)
							return v288
						}
					}
				} else {
					v117 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 16, 8)))
					if base.Ui64(v95) < base.Ui64(v117) {
						v187 = F___pthread_mutex_unlock(m, int32(18737152))
						mBase = m.M
						F__ZN5mtr_t6commitEv(m, v13)
						mBase = m.M
						v190 = m.ExcPending
						if v190 != 0 {
							v272 = int32(m.ExcTag)
							v273 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v13
							F__ZN5mtr_tD2Ev(m, v13)
							mBase = m.M
							v279 = m.ExcPending
							if v279 != 0 {
							} else {
								{
									m.ExcTag = uint32(v272)
									m.ExcVals[0] = uint64(v273)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v288 = int32(1)
							F__ZN5mtr_tD2Ev(m, v13)
							mBase = m.M
							v297 = m.ExcPending
							if v297 != 0 {
								return int32(0)
							} else {
								m.G0 = v13 + int32(720)
								return v288
							}
						}
					} else {
						v120 = base.AtomicLoad32_8u(m, v109, int32(24))
						if int32(0) <= base.I32_extend8_s(v120) {
							v191 = int32(1)
							base.AtomicStore32_8(m, v109, int32(24), v191)
							v194 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 25, 1))))
							if v194 == v191 {
								v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27616660, 0, 4)))
								if v198 == int32(0) {
									v239 = int32(27616660)
								} else {
									v204 = v198
									v206 = int32(27616660)
									for {
										v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 8)))
										v213 = base.B2i32(base.Ui64(v212) < base.Ui64(v95))
										if base.Ui64(v212) < base.Ui64(v95) {
											v214 = v206
										} else {
											v214 = v204
										}
										if base.Ui64(v212) < base.Ui64(v95) {
											v217 = int32(4)
										} else {
											v217 = int32(0)
										}
										v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204+v217)), 0, 4)))
										if v219 != 0 {
											v204 = v219
											v206 = v214
											continue
										} else {
											break
										}
										break
									}
									if v214 == int32(27616660) {
										v239 = int32(27616660)
									} else {
										v222 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 16, 8)))
										if base.Ui64(v222) <= base.Ui64(v95) {
											v239 = v214
										} else {
											v239 = int32(27616660)
										}
									}
								}
								v245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 24, 8)))
								v254 = v245
							} else {
								v254 = int64(0)
							}
							v257 = F___pthread_mutex_unlock(m, int32(18737152))
							mBase = m.M
							v259 = v109 + int32(24)
							v260 = F__ZL17recv_recover_pageP11buf_block_tR5mtr_tR11page_recv_tP11fil_space_ty(m, l1, v13, v259, l0, v254)
							mBase = m.M
							v261 = m.ExcPending
							if v261 != 0 {
								v272 = int32(m.ExcTag)
								v273 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								F__ZN5mtr_tD2Ev(m, v13)
								mBase = m.M
								v279 = m.ExcPending
								if v279 != 0 {
								} else {
									{
										m.ExcTag = uint32(v272)
										m.ExcVals[0] = uint64(v273)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v281 = int32(255)
								v282 = int32(0)
								base.AtomicStore32_8(m, v259, v282, v281)
								v288 = base.B2i32(v260 != v282)
								F__ZN5mtr_tD2Ev(m, v13)
								mBase = m.M
								v297 = m.ExcPending
								if v297 != 0 {
									return int32(0)
								} else {
									m.G0 = v13 + int32(720)
									return v288
								}
							}
						} else {
							v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4)))
							if v109 == v125 {
								v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 4, 4)))
								if v127 != 0 {
									v132 = v127
									for {
										v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4)))
										if v138 != 0 {
											v132 = v138
											continue
										} else {
											break
										}
										break
									}
									v154 = v132
								} else {
									v141 = v125
									for {
										v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
										v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v149)), 0, 4)))
										if v141 != v150 {
											v141 = v149
											continue
										} else {
											break
										}
										break
									}
									v154 = v149
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18737252, 0, 4))) = v154
							} else {
							}
							F__ZN10recv_sys_t5eraseENSt3__214__map_iteratorINS0_15__tree_iteratorINS0_12__value_typeIK9page_id_t11page_recv_tEEPNS0_11__tree_nodeIS7_PvEElEEEE(m, v109)
							mBase = m.M
							v175 = m.ExcPending
							if v175 != 0 {
								v272 = int32(m.ExcTag)
								v273 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v13
								F__ZN5mtr_tD2Ev(m, v13)
								mBase = m.M
								v279 = m.ExcPending
								if v279 != 0 {
								} else {
									{
										m.ExcTag = uint32(v272)
										m.ExcVals[0] = uint64(v273)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v187 = F___pthread_mutex_unlock(m, int32(18737152))
								mBase = m.M
								F__ZN5mtr_t6commitEv(m, v13)
								mBase = m.M
								v190 = m.ExcPending
								if v190 != 0 {
									v272 = int32(m.ExcTag)
									v273 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v13
									F__ZN5mtr_tD2Ev(m, v13)
									mBase = m.M
									v279 = m.ExcPending
									if v279 != 0 {
									} else {
										{
											m.ExcTag = uint32(v272)
											m.ExcVals[0] = uint64(v273)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v288 = int32(1)
									F__ZN5mtr_tD2Ev(m, v13)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
										return int32(0)
									} else {
										m.G0 = v13 + int32(720)
										return v288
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
func F__Z17row_prebuilt_freeP14row_prebuilt_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v33 int32
	_ = v33
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v156 int32
	_ = v156
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v199 int64
	_ = v199
	var v204 int32
	_ = v204
	var v207 int32
	_ = v207
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v229 int32
	_ = v229
	var v234 int32
	_ = v234
	var v240 int32
	_ = v240
	var v246 int32
	_ = v246
	var v253 int32
	_ = v253
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(78540783) {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749448), int32(8703928), int32(969))
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L18
	} else {
		goto L93
	}
L2:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8715533), int32(8703928), int32(973))
	mBase = m.M
	v246 = m.ExcPending
	if v246 != 0 {
		goto L18
	} else {
		goto L92
	}
L3:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8749411), int32(8703928), int32(977))
	mBase = m.M
	v240 = m.ExcPending
	if v240 != 0 {
		goto L18
	} else {
		goto L91
	}
L4:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790288), int32(8703928), int32(933))
	mBase = m.M
	v234 = m.ExcPending
	if v234 != 0 {
		goto L18
	} else {
		goto L90
	}
L5:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
	if v8 != int32(78540783) {
		goto L4
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8790244), int32(8703928), int32(932))
	mBase = m.M
	v229 = m.ExcPending
	if v229 != 0 {
		goto L18
	} else {
		goto L89
	}
L8:
	;
	v11 = int32(26423527)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4))) = v11
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v11
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4)))
	F___wrap_free(m, v16)
	mBase = m.M
	v18, v18__h = 0x0, 0x0
	v19 = int32(0)
	base.Simd_p_v128_store(m, v15, v19, v18, v18__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 92, 4))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = v19
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 44, 4))) = int32(8)
	goto L9
L9:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 92, 4)))
	F___wrap_free(m, v30)
	mBase = m.M
	v32, v32__h = 0x0, 0x0
	v33 = int32(0)
	base.Simd_p_v128_store(m, v29, v33, v32, v32__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 92, 4))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 48, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 4))) = v33
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 44, 4))) = int32(8)
	goto L10
L10:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	if v43 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v56 != 0 {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	F_dlfree(m, v43)
	mBase = m.M
	goto L11
L13:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v47 == int32(0) {
		goto L12
	} else {
		goto L14
	}
L14:
	;
	v51 = F_malloc_usable_size(m, v43)
	mBase = m.M
	v54 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v51))
	goto L12
L15:
	;
	F__Z24que_graph_free_recursivePv(m, v56)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if v59 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	return
L19:
	;
	goto L17
L20:
	;
	F__Z24que_graph_free_recursivePv(m, v59)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L18
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
	if v62 != 0 {
		goto L24
	} else {
		goto L25
	}
L23:
	;
	goto L22
L24:
	;
	F__Z24que_graph_free_recursivePv(m, v62)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L18
	} else {
		goto L27
	}
L25:
	;
	goto L26
L26:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	if v65 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L26
L28:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	if v66 != 0 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v84 == int32(0) {
		goto L38
	} else {
		goto L39
	}
L31:
	;
	v69 = v66
	goto L34
L32:
	;
	goto L33
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4))) = int32(0)
	goto L30
L34:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v65, v69)
	mBase = m.M
	v73 = m.ExcPending
	if v73 != 0 {
		goto L18
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	if v71 != 0 {
		v69 = v71
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4)))
	if v101 != 0 {
		goto L45
	} else {
		goto L46
	}
L39:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
	if v87 == int32(0) {
		goto L38
	} else {
		goto L40
	}
L40:
	;
	v92 = v87
	goto L41
L41:
	;
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v92)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v84, v92)
	mBase = m.M
	v96 = m.ExcPending
	if v96 != 0 {
		goto L18
	} else {
		goto L43
	}
L42:
	;
	goto L38
L43:
	;
	if v94 != 0 {
		v92 = v94
		goto L41
	} else {
		goto L44
	}
L44:
	;
	goto L42
L45:
	;
	v103 = v101 - int32(4)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 0, 4)))
	if v104 != int32(923124507) {
		goto L1
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v204 != 0 {
		goto L75
	} else {
		goto L76
	}
L48:
	;
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v108 = v101 + v107
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	if v109 != int32(923124507) {
		goto L3
	} else {
		goto L49
	}
L49:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 4, 4)))
	if v112 != int32(923124507) {
		goto L1
	} else {
		goto L50
	}
L50:
	;
	v116 = v108 + int32(8)
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	if v116 != v117 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	v119 = v116 + v107
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 4)))
	if v120 != int32(923124507) {
		goto L3
	} else {
		goto L52
	}
L52:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 4, 4)))
	if v123 != int32(923124507) {
		goto L1
	} else {
		goto L53
	}
L53:
	;
	v127 = v119 + int32(8)
	v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 4)))
	if v127 != v128 {
		goto L2
	} else {
		goto L54
	}
L54:
	;
	v130 = v127 + v107
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v131 != int32(923124507) {
		goto L3
	} else {
		goto L55
	}
L55:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 4, 4)))
	if v134 != int32(923124507) {
		goto L1
	} else {
		goto L56
	}
L56:
	;
	v138 = v130 + int32(8)
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v138 != v139 {
		goto L2
	} else {
		goto L57
	}
L57:
	;
	v141 = v138 + v107
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 0, 4)))
	if v142 != int32(923124507) {
		goto L3
	} else {
		goto L58
	}
L58:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	if v145 != int32(923124507) {
		goto L1
	} else {
		goto L59
	}
L59:
	;
	v149 = v141 + int32(8)
	v150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 4)))
	if v149 != v150 {
		goto L2
	} else {
		goto L60
	}
L60:
	;
	v152 = v149 + v107
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 0, 4)))
	if v153 != int32(923124507) {
		goto L3
	} else {
		goto L61
	}
L61:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v152)), 4, 4)))
	if v156 != int32(923124507) {
		goto L1
	} else {
		goto L62
	}
L62:
	;
	v160 = v152 + int32(8)
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v160 != v161 {
		goto L2
	} else {
		goto L63
	}
L63:
	;
	v163 = v160 + v107
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 4)))
	if v164 != int32(923124507) {
		goto L3
	} else {
		goto L64
	}
L64:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 4, 4)))
	if v167 != int32(923124507) {
		goto L1
	} else {
		goto L65
	}
L65:
	;
	v171 = v163 + int32(8)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
	if v171 != v172 {
		goto L2
	} else {
		goto L66
	}
L66:
	;
	v174 = v171 + v107
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	if v175 != int32(923124507) {
		goto L3
	} else {
		goto L67
	}
L67:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 4, 4)))
	if v178 != int32(923124507) {
		goto L1
	} else {
		goto L68
	}
L68:
	;
	v182 = v174 + int32(8)
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
	if v182 != v183 {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182+v107)), 0, 4)))
	if v186 != int32(923124507) {
		goto L3
	} else {
		goto L70
	}
L70:
	;
	if v103 == int32(0) {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	goto L47
L72:
	;
	F_dlfree(m, v103)
	mBase = m.M
	goto L71
L73:
	;
	v192 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v192 == int32(0) {
		goto L72
	} else {
		goto L74
	}
L74:
	;
	v196 = F_malloc_usable_size(m, v103)
	mBase = m.M
	v199 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v196))
	goto L72
L75:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v204, int32(1))
	mBase = m.M
	v207 = m.ExcPending
	if v207 != 0 {
		goto L18
	} else {
		goto L78
	}
L76:
	;
	goto L77
L77:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v208 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	goto L77
L79:
	;
	v211 = base.AtomicRmwSub32(m, v208, int32(352), int32(1))
	goto L81
L80:
	;
	goto L81
L81:
	;
	v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212)), 8, 4)))
	if v213 != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v216 = v213
	goto L85
L83:
	;
	goto L84
L84:
	;
	return
L85:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v216)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v212, v216)
	mBase = m.M
	v220 = m.ExcPending
	if v220 != 0 {
		goto L18
	} else {
		goto L87
	}
L86:
	;
	goto L84
L87:
	;
	if v218 != 0 {
		v216 = v218
		goto L85
	} else {
		goto L88
	}
L88:
	;
	goto L86
L89:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L90:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L91:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L92:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L93:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__Z17set_field_to_nullP5Field(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 508, 1))))
	if v10&int32(1) != 0 {
		v14 = v10 | int32(2)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 508, 1))) = uint8(v14)
		v51 = int32(-1)
		m.G0 = v7 + int32(16)
		return v51
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		if v16 != 0 {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
			v19 = v17 | v18
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))) = uint8(v19)
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 192, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v51 = int32(0)
				m.G0 = v7 + int32(16)
				return v51
			}
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 192, 4)))
			v30 = m.T0[v29].(func(*base.Module, int32) int32)(m, l0)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				return int32(0)
			} else {
				v32 = int32(0)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 32, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10364, 4)))
				switch v35 {
				case 0, 1:
					v51 = v32
					m.G0 = v7 + int32(16)
					return v51
				case 2:
					F__ZNK5Field11set_warningEN21Sql_state_errno_level18enum_warning_levelEjim(m, l0, int32(1265), int32(0))
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						v51 = v32
						m.G0 = v7 + int32(16)
						return v51
					}
				case 3:
					v40 = int32(-1)
					v41 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 10447, 1))))
					if v41 != 0 {
						v51 = v40
						m.G0 = v7 + int32(16)
						return v51
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v42
						F_my_error(m, int32(1265), int32(0), v7)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return int32(0)
						} else {
							v51 = v40
							m.G0 = v7 + int32(16)
							return v51
						}
					}
				default:
					v51 = int32(-1)
					m.G0 = v7 + int32(16)
					return v51
				}
			}
		}
	}
}
func F__Z17tdc_release_shareP11TABLE_SHARE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v7 = F___pthread_mutex_lock(m, v4+int32(400))
	mBase = m.M
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 488, 4)))
	if base.Ui32(int32(2)) <= base.Ui32(v9) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 488, 4))) = v9 - int32(1)
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 727, 1))))
		if v15 == int32(0) {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			v20 = v18 + int32(428)
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			if v22 == int32(0) {
				v26 = F___private_cond_signal(m, v20, int32(-1))
				mBase = m.M
			} else {
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 12, 4)))
				if v27 != 0 {
					v29 = v18 + int32(436)
					for {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
						v36 = base.AtomicRmwCmpxchg32(m, v29, int32(0), v32, v32+int32(1))
						if v32 != v36 {
							continue
						} else {
							break
						}
						break
					}
					F___wasilibc_futex_wake_wasix(m, v29, int32(2147483647))
					mBase = m.M
				} else {
				}
			}
		} else {
		}
		v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		v49 = F___pthread_mutex_unlock(m, v46+int32(400))
		mBase = m.M
		return
	} else {
		v50 = int32(400)
		v52 = F___pthread_mutex_unlock(m, v8+v50)
		mBase = m.M
		v54 = F___pthread_mutex_lock(m, int32(27749744))
		mBase = m.M
		v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		v58 = F___pthread_mutex_lock(m, v55+v50)
		mBase = m.M
		v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
		v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 488, 4)))
		v62 = v60 - int32(1)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 488, 4))) = v62
		if v62 != 0 {
			v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 727, 1))))
			if v64 == int32(0) {
				v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
				v69 = v67 + int32(428)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4)))
				if v71 == int32(0) {
					v75 = F___private_cond_signal(m, v69, int32(-1))
					mBase = m.M
				} else {
					v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 12, 4)))
					if v76 != 0 {
						v78 = v67 + int32(436)
						for {
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
							v85 = base.AtomicRmwCmpxchg32(m, v78, int32(0), v81, v81+int32(1))
							if v81 != v85 {
								continue
							} else {
								break
							}
							break
						}
						F___wasilibc_futex_wake_wasix(m, v78, int32(2147483647))
						mBase = m.M
					} else {
					}
				}
			} else {
			}
			v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			v98 = F___pthread_mutex_unlock(m, v95+int32(400))
			mBase = m.M
			v100 = F___pthread_mutex_unlock(m, int32(27749744))
			mBase = m.M
			return
		} else {
			v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
			v102 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 392, 1))))
			if v102 == int32(0) {
				v107 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, int32(27749888), int32(0), 4)))))
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27749720, 0, 4)))
				if base.Ui32(v107) <= base.Ui32(v109) {
					v116 = int32(18768436)
					v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18768436, 0, 4)))
					v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 480, 4))) = v118
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 0, 4))) = v101
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v101)), 484, 4))) = v117
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18768436, 0, 4))) = v101 + int32(480)
					v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
					v129 = F___pthread_mutex_unlock(m, v126+int32(400))
					mBase = m.M
					v131 = F___pthread_mutex_unlock(m, int32(27749744))
					mBase = m.M
					return
				} else {
					v112 = F___pthread_mutex_unlock(m, int32(27749744))
					mBase = m.M
					v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
					F__ZL26tdc_delete_share_from_hashP11TDC_element(m, v113)
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return
					} else {
						return
					}
				}
			} else {
				v112 = F___pthread_mutex_unlock(m, int32(27749744))
				mBase = m.M
				v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
				F__ZL26tdc_delete_share_from_hashP11TDC_element(m, v113)
				mBase = m.M
				v115 = m.ExcPending
				if v115 != 0 {
					return
				} else {
					return
				}
			}
		}
	}
}
