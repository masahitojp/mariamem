package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL8wrap_tvcP3THDP13st_select_lexS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v65 int32
	_ = v65
	var v68 int64
	_ = v68
	var v89 int32
	_ = v89
	var v236 int32
	_ = v236
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v266, v266__h uint64
	_, _ = v266, v266__h
	var v267 int32
	_ = v267
	var v270 int64
	_ = v270
	var v278 int32
	_ = v278
	var v294 int32
	_ = v294
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v346 int32
	_ = v346
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v446 int64
	_ = v446
	var v456 int32
	_ = v456
	var v467 int32
	_ = v467
	var v473 int32
	_ = v473
	var v494, v494__h uint64
	_, _ = v494, v494__h
	var v529 int32
	_ = v529
	var v531 int32
	_ = v531
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v543 int32
	_ = v543
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v563 int32
	_ = v563
	var v568 int32
	_ = v568
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v573, v573__h uint64
	_, _ = v573, v573__h
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v597 int32
	_ = v597
	var v603 int32
	_ = v603
	var v606 int64
	_ = v606
	var v609 int32
	_ = v609
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v621 int32
	_ = v621
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v631 int32
	_ = v631
	var v633 int64
	_ = v633
	var v635 int64
	_ = v635
	var v637 int64
	_ = v637
	var v640 int64
	_ = v640
	var v642 int64
	_ = v642
	var v644 int64
	_ = v644
	var v650 int64
	_ = v650
	var v662 int32
	_ = v662
	var v663 int32
	_ = v663
	var v668 int32
	_ = v668
	var v671 int32
	_ = v671
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v679 int32
	_ = v679
	var v682 int32
	_ = v682
	var v683 int32
	_ = v683
	var v686 int32
	_ = v686
	var v687 int32
	_ = v687
	var v688 int32
	_ = v688
	var v689 int32
	_ = v689
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v703 int32
	_ = v703
	var v706 int32
	_ = v706
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v720 int32
	_ = v720
	var v723 int32
	_ = v723
	var v725 int64
	_ = v725
	var v727, v727__h uint64
	_, _ = v727, v727__h
	var v750 int32
	_ = v750
	var v756 int64
	_ = v756
	var v794 int32
	_ = v794
	var v805 int32
	_ = v805
	var v807 int32
	_ = v807
	var v843 int32
	_ = v843
	var v845 int32
	_ = v845
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v855 int32
	_ = v855
	var v865 int32
	_ = v865
	var v868 int32
	_ = v868
	var v871 int32
	_ = v871
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v880 int32
	_ = v880
	var v885 int32
	_ = v885
	var v887 int32
	_ = v887
	var v888 int32
	_ = v888
	var v894 int32
	_ = v894
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v914 int32
	_ = v914
	var v915 int32
	_ = v915
	var v917 int32
	_ = v917
	var v920 int32
	_ = v920
	var v921 int32
	_ = v921
	var v927 int32
	_ = v927
	var v928 int32
	_ = v928
	var v932 int32
	_ = v932
	var v933 int32
	_ = v933
	var v937 int32
	_ = v937
	var v938 int32
	_ = v938
	var v939 int32
	_ = v939
	var v940 int32
	_ = v940
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v958 int32
	_ = v958
	var v960 int32
	_ = v960
	var v962 int32
	_ = v962
	var v964 int32
	_ = v964
	var v972 int32
	_ = v972
	var v973 int32
	_ = v973
	var v975 int32
	_ = v975
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v983 int32
	_ = v983
	var v991 int32
	_ = v991
	v4 = int32(0)
	v12 = m.G0
	v14 = v12 - int32(48)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v4
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(16782440)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	if v23 == int32(5) {
		v49 = v4
	} else {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
		if v27 == int32(3) {
			v49 = v4
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
			if v30 == v31 {
				v49 = v4
			} else {
				v34 = v14 + int32(20)
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 4))) = v35
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 4, 4))) = v37
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 12, 4))) = v39
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v41
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v43
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9964, 4)))
				v49 = v47
			}
		}
	}
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v52 = F_alloc_root(m, v50, int32(712))
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		m.ExcPending = 0
		m.G0 = v14
		F__ZSt9terminatev(m)
		mBase = m.M
		v61 = m.ExcPending
		if v61 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v52 == int32(0) {
			if v49 != 0 {
				v972 = v14 + int32(20)
				v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
				v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
				v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
				v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
				v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
				v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
			} else {
			}
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
			v991 = int32(0)
			m.G0 = v14 + int32(48)
			return v991
		} else {
			v64, v64__h = 0x0, 0x0
			v65 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4))) = v65
			v68 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 8))) = v68
			base.Simd_p_v128_store(m, v52, v65, v64, v64__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 44, 8))) = v68
			base.Simd_p_v128_store(m, v52, int32(52), v64, v64__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v65
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 8))) = v68
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 1))) = uint8(v65)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 72, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 68, 4))) = int32(4229)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 4))) = v65
			v89 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 172, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 216, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 208, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 228, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = v52 + int32(172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 188, 4))) = v52 + int32(184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 212, 4))) = v52 + int32(208)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 240, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 224, 4))) = v52 + int32(220)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 220, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 232, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 236, 4))) = v52 + int32(232)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 252, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 244, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 248, 4))) = v52 + int32(244)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 264, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 256, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 260, 4))) = v52 + int32(256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 276, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 268, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 272, 4))) = v52 + int32(268)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 300, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 284, 4))) = v52 + int32(280)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 280, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 312, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 296, 4))) = v52 + int32(292)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 292, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 304, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 308, 4))) = v52 + int32(304)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 328, 4))) = v52 + int32(324)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 340, 4))) = v52 + int32(336)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 352, 4))) = v52 + int32(348)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 356, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 368, 4))) = v65
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 320, 8))) = v68
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 332, 8))) = v68
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 344, 8))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 380, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 364, 4))) = v52 + int32(360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 360, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 372, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 376, 4))) = v52 + int32(372)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 392, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 452, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 428, 4))) = v52 + int32(424)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 420, 8))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 416, 4))) = v52 + int32(412)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 408, 8))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 404, 4))) = v52 + int32(400)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 396, 8))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 388, 4))) = v52 + int32(384)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 384, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 464, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 448, 4))) = v52 + int32(444)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 444, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 484, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 460, 4))) = v52 + int32(456)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 456, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 480, 4))) = v52 + int32(476)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4))) = v89
			v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 688, 4))) = v65
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 596, 8))) = v68
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 8))) = v68
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4))) = v236 & int32(-97)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 704, 4))) = v65
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 684, 4))) = v52 + int32(680)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 680, 4))) = v89
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 700, 4))) = v52 + int32(696)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 696, 4))) = v89
			v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
			v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 2360, 4)))
			v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4052, 4)))
			v262 = v260 + int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v259)), 4052, 4))) = v262
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 96, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 588, 4))) = v262
			v266, v266__h = 0x0, 0x0
			v267 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4))) = v267
			v270 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 8))) = v270
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 320, 8))) = v270
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 40, 1))) = uint8(v267)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 240, 4))) = v267
			v278 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 232, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 312, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 304, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 288, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 368, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 280, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 328, 4))) = v52 + int32(324)
			v294 = v52 + int32(232)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 236, 4))) = v294
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 160, 4))) = v294
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 308, 4))) = v52 + int32(304)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 284, 4))) = v52 + int32(280)
			v303 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 41, 1))))
			v305 = v303 & int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 41, 1))) = uint8(v305)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 392, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 364, 4))) = v52 + int32(360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 360, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 384, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 388, 4))) = v52 + int32(384)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 228, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 220, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 224, 4))) = v52 + int32(220)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 612, 4))) = int32(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 436, 8))) = v270
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 432, 2))) = uint16(v267)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 192, 4))) = v267
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 120, 8))) = v270
			base.Simd_p_v128_store(m, v52, int32(104), v266, v266__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 184, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 188, 4))) = v52 + int32(184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 576, 4))) = v267
			v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4))) = v346&int32(-33554432) | int32(57344)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 1))) = uint8(v267)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 68, 4))) = int32(4229)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 80, 4))) = v267
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 630, 1))) = uint8(v267)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 552, 4))) = v267
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 8))) = v270
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 500, 8))) = v270
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 608, 4))) = v267
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 621, 8))) = v270
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = v267
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 616, 8))) = v270
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 648, 1))) = uint8(v267)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 688, 4))) = v267
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 632, 8))) = v270
			base.Simd_p_v128_store(m, v52, int32(528), v266, v266__h)
			base.Simd_p_v128_store(m, v52, int32(512), v266, v266__h)
			base.Simd_p_v128_store(m, v52, int32(560), v266, v266__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 64, 4))) = v52
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 704, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 684, 4))) = v52 + int32(680)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 680, 4))) = v278
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 700, 4))) = v52 + int32(696)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 696, 4))) = v278
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 692, 1))) = uint8(v267)
			base.Simd_p_v128_store(m, v52, int32(592), v266, v266__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 644, 4))) = v267
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 472, 4))) = v267
			base.Simd_p_v128_store(m, v52, int32(144), v266, v266__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 640, 4))) = v267
			v412 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 264, 4))) = v412
			v415 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 244, 4))) = v415
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 252, 4))) = v412
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 332, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 256, 4))) = v415
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 248, 4))) = v52 + int32(244)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 340, 4))) = v52 + int32(336)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 260, 4))) = v52 + int32(256)
			v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 356, 4)))
			if v432 == v412 {
			} else {
				v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4)))
				if v435 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432)), 8, 4))) = int32(0)
				}
			}
			v440 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 592, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 508, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 108, 4))) = v440
			v446 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 8))) = v446
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 168, 4))) = v440
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 580, 8))) = v446
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 216, 4))) = v440
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 32, 8))) = v446
			v456 = int32(18586424)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 208, 4))) = v456
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 436, 8))) = v446
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 432, 2))) = uint16(v440)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 396, 8))) = v446
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 136, 4))) = v440
			v467 = v52 + int32(208)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 212, 4))) = v467
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 404, 4))) = v52 + int32(400)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 204, 4))) = v467
			v473 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4))) = v473 & int32(-16259085)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 612, 4))) = int32(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 196, 8))) = v446
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 180, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 172, 4))) = v456
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 176, 4))) = v52 + int32(172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 556, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 164, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 144, 4))) = v440
			v494, v494__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v52, int32(656), v494, v494__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 676, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 476, 4))) = v456
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 480, 4))) = v52 + int32(476)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 484, 8))) = v446
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 152, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 276, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 604, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 544, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 272, 4))) = v52 + int32(268)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 268, 4))) = v456
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 629, 1))) = uint8(v440)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 548, 1))) = uint8(v440)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 472, 4))) = v440
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 492, 4))) = int32(2)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 640, 8))) = v446
			v529 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 548, 1))) = uint8(v529)
			v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 608, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 608, 4))) = v531
			v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 560, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 560, 4))) = v533
			v535 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 41, 1))))
			v538 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 41, 1))))
			v541 = v535&int32(254) | v538&v529
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 41, 1))) = uint8(v541)
			v543 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 24, 4))) = v543
			v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4)))
			v548 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 496, 4))) = v545&int32(-262145) | v548&int32(262144)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2320, 4))) = v52
			v554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			v556 = F_alloc_root(m, v554, int32(176))
			mBase = m.M
			v557 = m.ExcPending
			if v557 != 0 {
				m.ExcPending = 0
				m.G0 = v14
				F__ZSt9terminatev(m)
				mBase = m.M
				v563 = m.ExcPending
				if v563 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if v556 == int32(0) {
					if v49 != 0 {
						v972 = v14 + int32(20)
						v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
						v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
						v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
						v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
						v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
						v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
					} else {
					}
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
					v991 = int32(0)
					m.G0 = v14 + int32(48)
					return v991
				} else {
					v568 = int32(16786520)
					v570 = int32(16786536)
					v572 = int32(0)
					v573, v573__h = 0x0, 0x0
					v574 = int32(18521900)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 12, 4))) = v574
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 10, 1))) = uint8(v572)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 8, 2))) = uint16(v572)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 4, 4))) = v572
					v583 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521912, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4))) = int32(16260496)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 16, 4))) = int32(6)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 28, 4))) = v574
					base.Simd_p_v128_store(m, v556, int32(32), v573, v573__h)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 48, 2))) = uint16(v572)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 68, 8))) = int64(-72057594037927932)
					v597 = int32(61)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 76, 1))) = uint8(v597)
					if v583&int32(4096) != 0 {
						v603 = int32(223)
					} else {
						v603 = int32(255)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 20, 4))) = v603
					v606 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 60, 8))) = v606
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 52, 8))) = v606
					v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 24, 4))) = v609
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v556
					v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v612)), 2320, 4)))
					if v613 == int32(0) {
					} else {
						v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 560, 4)))
						v617 = int32(1)
						if base.Ui32(v617) < base.Ui32(v616-v617) {
						} else {
							v621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 512, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v613)), 512, 4))) = v621 + int32(1)
						}
					}
					v625 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 80, 4))) = v625
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4))) = int32(16261360)
					v629 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 68, 2))))
					v631 = v629 & int32(65531)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 68, 2))) = uint16(v631)
					v633 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 84, 8))) = v633
					v635 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 92, 8))) = v635
					v637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 108, 4))) = v52 + int32(44)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 100, 8))) = v637
					v640 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 112, 8))) = v640
					v642 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 120, 8))) = v642
					v644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 144, 4))) = int32(131071)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 136, 8))) = int64(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 128, 8))) = v644
					v650 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786536, 0, 8)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 172, 4))) = v625
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 148, 4))) = int32(16266812)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 0, 4))) = int32(16265924)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 52, 8))) = v650
					base.Simd_p_v128_store(m, v556, int32(152), v573, v573__h)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 168, 1))) = uint8(v625)
					v662 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v662)), 2320, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 16, 4))) = int32(2)
					if v663 == v625 {
					} else {
						v668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 560, 4)))
						if v668 == int32(1) {
						} else {
							v671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 528, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v663)), 528, 4))) = v671 + int32(1)
						}
					}
					v675 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 70, 2))))
					v677 = v675 | int32(4)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v556)), 70, 2))) = uint16(v677)
					v679 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
					v682 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v679)), 2320, 4)))
					v683 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v682)), 560, 4)))
					if v683 == int32(12) {
						v686 = v679 + int32(1608)
					} else {
						v686 = v682
					}
					v687 = F__ZN13st_select_lex16add_item_to_listEP3THDP4Item(m, v686, l0, v556)
					mBase = m.M
					v688 = m.ExcPending
					if v688 != 0 {
						return int32(0)
					} else {
						if v687 != 0 {
							if v49 != 0 {
								v972 = v14 + int32(20)
								v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
								v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
								v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
								v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
								v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
								v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
							} else {
							}
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
							v991 = int32(0)
							m.G0 = v14 + int32(48)
							return v991
						} else {
							v689 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 592, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 592, 4))) = v689 + int32(1)
							v694 = v16 + int32(2324)
							v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 16, 4))) = v696
							if v696 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v696)), 20, 4))) = v52 + int32(16)
							} else {
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 20, 4))) = v694
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v694)), 0, 4))) = v52
							v703 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4))) = v703
							if v703 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v703)), 4, 4))) = v52
							} else {
							}
							v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4))) = v706
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 4))) = v52
							v709 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4))) = v709
							v711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v713 = F_alloc_root(m, v711, int32(1488))
							mBase = m.M
							v714 = m.ExcPending
							if v714 != 0 {
								m.ExcPending = 0
								m.G0 = v14
								F__ZSt9terminatev(m)
								mBase = m.M
								v720 = m.ExcPending
								if v720 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								if v713 == int32(0) {
									if v49 != 0 {
										v972 = v14 + int32(20)
										v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
										v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
										v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
										v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
										v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
										v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
									} else {
									}
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
									v991 = int32(0)
									m.G0 = v14 + int32(48)
									return v991
								} else {
									v723 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 24, 4))) = v723
									v725 = int64(0)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 16, 8))) = v725
									v727, v727__h = 0x0, 0x0
									base.Simd_p_v128_store(m, v713, v723, v727, v727__h)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 552, 8))) = v725
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 44, 4))) = v723
									base.Simd_p_v128_store(m, v713, int32(560), v727, v727__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 736, 4))) = v723
									base.Simd_p_v128_store(m, v713, int32(68), v727, v727__h)
									base.Simd_p_v128_store(m, v713, int32(84), v727, v727__h)
									base.Simd_p_v128_store(m, v713, int32(428), v727, v727__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 748, 4))) = v723
									v750 = int32(18586424)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 728, 4))) = v750
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1368, 8))) = v725
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1316, 8))) = v725
									v756 = int64(1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1308, 8))) = v756
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1300, 8))) = v756
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1268, 8))) = v725
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1260, 8))) = v756
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1252, 8))) = v756
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1352, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 820, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 804, 4))) = int32(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 740, 4))) = v750
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 732, 4))) = v713 + int32(728)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 744, 4))) = v713 + int32(740)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1400, 1))) = uint8(v723)
									base.Simd_p_v128_store(m, v713, int32(1384), v727, v727__h)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1432, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1444, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1456, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1448, 4))) = v750
									v794 = v713 + int32(1448)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1452, 4))) = v794
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1468, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1460, 4))) = v750
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1464, 4))) = v713 + int32(1460)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1476, 4))) = v723
									v805 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1472, 1))))
									v807 = v805 & int32(79)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1472, 1))) = uint8(v807)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 32, 8))) = v725
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 40, 1))) = uint8(v723)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1440, 4))) = v723
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1400, 1))) = uint8(v723)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1392, 8))) = v725
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1384, 8))) = int64(-1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 24, 4))) = int32(4)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1456, 4))) = v723
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1432, 8))) = v725
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1368, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1352, 4))) = v723
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1448, 4))) = v750
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1472, 1))) = uint8(v723)
									base.Simd_p_v128_store(m, v713, int32(1408), v727, v727__h)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1360, 8))) = v725
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1452, 4))) = v794
									v843 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 41, 1))))
									v845 = v843 & int32(252)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 41, 1))) = uint8(v845)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1424, 4))) = v723
									v849 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1480, 1))))
									v851 = v849 & int32(240)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1480, 1))) = uint8(v851)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 1428, 4))) = l0
									v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4))) = v855
									if v855 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v855)), 4, 4))) = v713
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 4, 4))) = v52 + int32(12)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4))) = v713
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 8, 4))) = v52
									v865 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 41, 1))))
									v868 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 41, 1))))
									v871 = v865&int32(254) | v868&int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 41, 1))) = uint8(v871)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4))) = l1
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v713
									v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4)))
									v876 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 4, 4))) = v876 + int32(12)
									v880 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v880)), 0, 4))) = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = int32(5)
									v885 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
									v887 = F_alloc_root(m, v885, int32(20))
									mBase = m.M
									v888 = m.ExcPending
									if v888 != 0 {
										m.ExcPending = 0
										m.G0 = v14
										F__ZSt9terminatev(m)
										mBase = m.M
										v894 = m.ExcPending
										if v894 != 0 {
											return int32(0)
										} else {
											base.Wasm_trap_unreachable()
											for {
											}
										}
									} else {
										if v887 == int32(0) {
											if v49 != 0 {
												v972 = v14 + int32(20)
												v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
												v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
												v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
												v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
												v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
												v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
											} else {
											}
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
											v991 = int32(0)
											m.G0 = v14 + int32(48)
											return v991
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 12, 4))) = int32(1)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 8, 4))) = int32(18561992)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 4, 4))) = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 0, 4))) = int32(27473544)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 16, 4))) = v713
											if l2 != 0 {
												v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 544, 4)))
												v908 = v906
											} else {
												v908 = int32(0)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v908
											v914 = F_my_snprintf(m, v14+int32(42), int32(6), int32(8428867), v14)
											mBase = m.M
											v915 = m.ExcPending
											if v915 != 0 {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v914
												v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
												v920 = F_strmake_root(m, v917, v14+int32(42), v914)
												mBase = m.M
												v921 = m.ExcPending
												if v921 != 0 {
													return int32(0)
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v920
													if v920 == int32(0) {
														if v49 != 0 {
															v972 = v14 + int32(20)
															v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
															v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
															v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
															v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
															v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
															v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
														} else {
														}
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
														v991 = int32(0)
														m.G0 = v14 + int32(48)
														return v991
													} else {
														v927 = int32(0)
														v928 = int32(3)
														v932 = F__ZN13st_select_lex17add_table_to_listEP3THDP11Table_identPK25st_mysql_const_lex_stringm13thr_lock_type13enum_mdl_typeP4ListI10Index_hintEPS9_I6StringEP19st_mysql_lex_string(m, v52, l0, v887, v14+int32(12), v927, v928, v928, v927, v927)
														mBase = m.M
														v933 = m.ExcPending
														if v933 != 0 {
															return int32(0)
														} else {
															if v932 == int32(0) {
																if v49 != 0 {
																	v972 = v14 + int32(20)
																	v973 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v973
																	v975 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v975
																	v977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v977
																	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 8, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v979
																	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 4, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v981
																	v983 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v972)), 12, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v983
																} else {
																}
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v20)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
																v991 = int32(0)
																m.G0 = v14 + int32(48)
																return v991
															} else {
																F__ZN13st_select_lex16add_joined_tableEP10TABLE_LIST(m, v52, v932)
																mBase = m.M
																v937 = m.ExcPending
																if v937 != 0 {
																	return int32(0)
																} else {
																	v938 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 12, 4)))
																	v939 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v938)), 528, 4)))
																	v940 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 324, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 52, 4))) = v940
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 48, 4))) = v940
																	v943 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 528, 4)))
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 528, 4))) = v939 + v943
																	v946 = int32(10)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v940)), 481, 1))) = uint8(v946)
																	v948 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))))
																	v950 = v948 | int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 4161, 1))) = uint8(v950)
																	if v49 != 0 {
																		v953 = v14 + int32(20)
																		v954 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 8, 4))) = v954
																		v956 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 4, 4))) = v956
																		v958 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4))) = v958
																		v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 8, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v960
																		v962 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 4, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v962
																		v964 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v953)), 12, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = v964
																	} else {
																	}
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 2392, 4))) = v17
																	v991 = v52
																	m.G0 = v14 + int32(48)
																	return v991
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
					}
				}
			}
		}
	}
}
