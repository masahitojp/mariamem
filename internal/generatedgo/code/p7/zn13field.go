package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN13Field_decimal5storeEd(m *base.Module, l0 int32, l1 float64) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v25 int32
	_ = v25
	var v35 int32
	_ = v35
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
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	v7 = m.G0
	v9 = v7 - int32(352)
	m.G0 = v9
	if base.F64_lt(l1, float64(0)) == int32(0) {
		if base.Ui64(int64(-9007199254740992)) <= base.Ui64(base.I64_reinterpret_f64(l1)<<(uint(int64(1))%64)) {
			F__ZN13Field_decimal8overflowEb(m, l0, base.F64_lt(l1, float64(0)))
			mBase = m.M
			v35 = m.ExcPending
			if v35 != 0 {
				return int32(0)
			} else {
				v61 = int32(1)
				m.G0 = v9 + int32(352)
				return v61
			}
		} else {
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
			v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
			v39 = F_my_fcvt(m, l1, v38, v9)
			mBase = m.M
			v40 = m.ExcPending
			if v40 != 0 {
				return int32(0)
			} else {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				if base.Ui32(v41) < base.Ui32(v39) {
					F__ZN13Field_decimal8overflowEb(m, l0, base.F64_lt(l1, float64(0)))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						v61 = int32(1)
						m.G0 = v9 + int32(352)
						return v61
					}
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v39 != v41 {
						v50 = v41 - v39
						if v50 != 0 {
							if v37 != 0 {
								v53 = int32(48)
							} else {
								v53 = int32(32)
							}
							base.MemoryFill(m, v48, v53, v50)
						} else {
						}
						v56 = v48 + v50
					} else {
						v56 = v48
					}
					if v39 != 0 {
						base.MemoryCopy(m, v56, v9, v39)
					} else {
					}
					v61 = int32(0)
					m.G0 = v9 + int32(352)
					return v61
				}
			}
		}
	} else {
		v15 = int32(1)
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
		if v16&v15 == int32(0) {
			if base.Ui64(int64(-9007199254740992)) <= base.Ui64(base.I64_reinterpret_f64(l1)<<(uint(int64(1))%64)) {
				F__ZN13Field_decimal8overflowEb(m, l0, base.F64_lt(l1, float64(0)))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v61 = int32(1)
					m.G0 = v9 + int32(352)
					return v61
				}
			} else {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 138, 1))))
				v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 2))))
				v39 = F_my_fcvt(m, l1, v38, v9)
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return int32(0)
				} else {
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
					if base.Ui32(v41) < base.Ui32(v39) {
						F__ZN13Field_decimal8overflowEb(m, l0, base.F64_lt(l1, float64(0)))
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v61 = int32(1)
							m.G0 = v9 + int32(352)
							return v61
						}
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if v39 != v41 {
							v50 = v41 - v39
							if v50 != 0 {
								if v37 != 0 {
									v53 = int32(48)
								} else {
									v53 = int32(32)
								}
								base.MemoryFill(m, v48, v53, v50)
							} else {
							}
							v56 = v48 + v50
						} else {
							v56 = v48
						}
						if v39 != 0 {
							base.MemoryCopy(m, v56, v9, v39)
						} else {
						}
						v61 = int32(0)
						m.G0 = v9 + int32(352)
						return v61
					}
				}
			}
		} else {
			F__ZN13Field_decimal8overflowEb(m, l0, int32(1))
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				v61 = v15
				m.G0 = v9 + int32(352)
				return v61
			}
		}
	}
}
func F__ZN13Field_xmltype5storeEPKcmPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	v7 = m.G0
	v9 = v7 - int32(544)
	m.G0 = v9
	if base.Ui32(l2) < base.Ui32(int32(4)) {
		v41 = v9 + int32(20)
		v43 = int32(512)
		base.MemoryFill(m, v41, int32(0), v43)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = l3
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = l2
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = l1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(16060348)
		v51 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v41, v43, l1, l2, l3)
		mBase = m.M
		v52 = m.ExcPending
		if v52 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v41
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8776576)
			F_my_error(m, int32(1525), int32(0), v9)
			mBase = m.M
			v59 = m.ExcPending
			if v59 != 0 {
				return int32(0)
			} else {
				v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				if v60 == int32(0) {
					v63 = int32(-1)
					v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 484, 4)))
					if v65 != 0 {
						v75 = v63
						m.G0 = v9 + int32(544)
						return v75
					} else {
						v68 = F__ZN10Field_blob5storeEPKcmPK15charset_info_st(m, l0, int32(8801538), int32(24), l3)
						mBase = m.M
						v69 = m.ExcPending
						if v69 != 0 {
							return int32(0)
						} else {
							v75 = v63
							m.G0 = v9 + int32(544)
							return v75
						}
					}
				} else {
					v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
					v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
					v72 = v70 | v71
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v72)
					v75 = int32(-1)
					m.G0 = v9 + int32(544)
					return v75
				}
			}
		}
	} else {
		v14 = v9 + int32(16)
		base.MemoryFill(m, v14, int32(0), int32(320))
		v20 = v9 + int32(160)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 280, 4))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 284, 4))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 276, 4))) = int32(128)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(7)
		v29 = F_my_xml_parse(m, v9+int32(16), l1, l2)
		mBase = m.M
		v32 = m.ExcPending
		if v32 != 0 {
			return int32(0)
		} else {
			F_my_xml_parser_free(m, v9+int32(16))
			mBase = m.M
			v36 = m.ExcPending
			if v36 != 0 {
				return int32(0)
			} else {
				if v29 != 0 {
					v41 = v9 + int32(20)
					v43 = int32(512)
					base.MemoryFill(m, v41, int32(0), v43)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 540, 4))) = l3
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 536, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 532, 4))) = l1
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(16060348)
					v51 = F__Z8err_convPcjPKcjPK15charset_info_st(m, v41, v43, l1, l2, l3)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v41
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8776576)
						F_my_error(m, int32(1525), int32(0), v9)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							if v60 == int32(0) {
								v63 = int32(-1)
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v64)), 484, 4)))
								if v65 != 0 {
									v75 = v63
									m.G0 = v9 + int32(544)
									return v75
								} else {
									v68 = F__ZN10Field_blob5storeEPKcmPK15charset_info_st(m, l0, int32(8801538), int32(24), l3)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										v75 = v63
										m.G0 = v9 + int32(544)
										return v75
									}
								}
							} else {
								v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
								v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 102, 1))))
								v72 = v70 | v71
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))) = uint8(v72)
								v75 = int32(-1)
								m.G0 = v9 + int32(544)
								return v75
							}
						}
					}
				} else {
					v37 = F__ZN10Field_blob5storeEPKcmPK15charset_info_st(m, l0, l1, l2, l3)
					mBase = m.M
					v38 = m.ExcPending
					if v38 != 0 {
						return int32(0)
					} else {
						v75 = v37
						m.G0 = v9 + int32(544)
						return v75
					}
				}
			}
		}
	}
}
func F__ZN13field_decimal3avgEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int64
	_ = v13
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v57 int64
	_ = v57
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v96 int32
	_ = v96
	var v99 int64
	_ = v99
	var v100 int32
	_ = v100
	var v105 int64
	_ = v105
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v110 int64
	_ = v110
	var v116 int64
	_ = v116
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v126 int32
	_ = v126
	var v128 int64
	_ = v128
	var v134 int32
	_ = v134
	var v135 int64
	_ = v135
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v150 int32
	_ = v150
	var v151 int64
	_ = v151
	var v157 int32
	_ = v157
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v173 int32
	_ = v173
	var v175 int64
	_ = v175
	var v182 int32
	_ = v182
	var v186 int64
	_ = v186
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int64
	_ = v209
	var v212 int64
	_ = v212
	var v216 int32
	_ = v216
	var v217 int64
	_ = v217
	var v218 int32
	_ = v218
	var v225 int32
	_ = v225
	var v228 int64
	_ = v228
	var v229 int32
	_ = v229
	var v234 int64
	_ = v234
	var v236 int64
	_ = v236
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v245 int64
	_ = v245
	var v250 int32
	_ = v250
	var v253 int32
	_ = v253
	var v259 int32
	_ = v259
	var v260 int64
	_ = v260
	var v267 int64
	_ = v267
	var v269 int32
	_ = v269
	var v275 int32
	_ = v275
	var v276 int64
	_ = v276
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v292 int32
	_ = v292
	var v298 int32
	_ = v298
	var v300 int64
	_ = v300
	var v307 int32
	_ = v307
	var v311 int64
	_ = v311
	var v325 int32
	_ = v325
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v336 int64
	_ = v336
	var v339 int64
	_ = v339
	var v343 int32
	_ = v343
	var v344 int64
	_ = v344
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v354 int64
	_ = v354
	var v356 int32
	_ = v356
	var v361 int64
	_ = v361
	var v363 int64
	_ = v363
	var v364 int64
	_ = v364
	var v366 int64
	_ = v366
	var v372 int64
	_ = v372
	var v377 int32
	_ = v377
	var v385 int32
	_ = v385
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v398 int32
	_ = v398
	var v401 int64
	_ = v401
	var v409 int64
	_ = v409
	var v412 int64
	_ = v412
	var v424 int32
	_ = v424
	var v429 int32
	_ = v429
	var v430 int32
	_ = v430
	var v432 int32
	_ = v432
	var v433 int32
	_ = v433
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v452 int32
	_ = v452
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v466 int32
	_ = v466
	var v471 int32
	_ = v471
	var v472 int32
	_ = v472
	var v475 int32
	_ = v475
	var v482 int32
	_ = v482
	var v488 int32
	_ = v488
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v510 int32
	_ = v510
	var v512 int32
	_ = v512
	var v515, v515__h uint64
	_, _ = v515, v515__h
	var v521 int32
	_ = v521
	var v523 int32
	_ = v523
	var v527 int32
	_ = v527
	var v531 int32
	_ = v531
	var v535 int32
	_ = v535
	var v544 int32
	_ = v544
	var v650 int32
	_ = v650
	var v652 int32
	_ = v652
	var v653 int32
	_ = v653
	var v654 int32
	_ = v654
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v662 int32
	_ = v662
	var v664 int32
	_ = v664
	var v680 int32
	_ = v680
	var v681 int32
	_ = v681
	var v685 int32
	_ = v685
	var v687 int32
	_ = v687
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v696 int32
	_ = v696
	var v698 int32
	_ = v698
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v710 int32
	_ = v710
	var v711 int32
	_ = v711
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int32
	_ = v719
	var v722 int32
	_ = v722
	var v725 int32
	_ = v725
	var v726 int32
	_ = v726
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v738 int32
	_ = v738
	var v741 int32
	_ = v741
	var v744 int32
	_ = v744
	var v747 int32
	_ = v747
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v771 int32
	_ = v771
	var v772 int32
	_ = v772
	var v773 int32
	_ = v773
	var v778 int32
	_ = v778
	var v784 int32
	_ = v784
	var v785 int32
	_ = v785
	var v794 int32
	_ = v794
	var v797 int32
	_ = v797
	var v806 int32
	_ = v806
	var v807 int32
	_ = v807
	var v818 int32
	_ = v818
	var v822 int32
	_ = v822
	var v825 int32
	_ = v825
	var v833 int32
	_ = v833
	var v835 int32
	_ = v835
	var v839 int32
	_ = v839
	var v840 int32
	_ = v840
	var v842 int32
	_ = v842
	var v844 int32
	_ = v844
	var v845 int32
	_ = v845
	var v857 int32
	_ = v857
	var v866 int32
	_ = v866
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v916 int32
	_ = v916
	var v917 int32
	_ = v917
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v934 int32
	_ = v934
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v937 int32
	_ = v937
	var v940 int32
	_ = v940
	var v954 int32
	_ = v954
	var v956 int32
	_ = v956
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v995 int32
	_ = v995
	var v999 int32
	_ = v999
	var v1004 int32
	_ = v1004
	var v1005 int32
	_ = v1005
	var v1017 int32
	_ = v1017
	var v1023 int32
	_ = v1023
	var v1029 int32
	_ = v1029
	var v1033 int32
	_ = v1033
	var v1034 int32
	_ = v1034
	var v1035 int32
	_ = v1035
	var v1044 int32
	_ = v1044
	var v1045 int32
	_ = v1045
	var v1046 int32
	_ = v1046
	var v1048 int32
	_ = v1048
	var v1050 int32
	_ = v1050
	var v1051 int32
	_ = v1051
	var v1055 int32
	_ = v1055
	var v1063 int32
	_ = v1063
	var v1068 int32
	_ = v1068
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1088 int32
	_ = v1088
	var v1099 int32
	_ = v1099
	var v1103 int32
	_ = v1103
	var v1105 int32
	_ = v1105
	var v1106 int32
	_ = v1106
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1117 int32
	_ = v1117
	var v1118 int32
	_ = v1118
	var v1119 int32
	_ = v1119
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1135 int32
	_ = v1135
	var v1147 int32
	_ = v1147
	var v1148 int32
	_ = v1148
	var v1150 int32
	_ = v1150
	var v1156 int32
	_ = v1156
	var v1167 int32
	_ = v1167
	var v1169 int32
	_ = v1169
	var v1170 int32
	_ = v1170
	var v1172 int32
	_ = v1172
	var v1180 int32
	_ = v1180
	var v1182 int32
	_ = v1182
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1191 int32
	_ = v1191
	var v1197 int32
	_ = v1197
	var v1199 int32
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1201 int32
	_ = v1201
	var v1202 int32
	_ = v1202
	var v1204 int32
	_ = v1204
	var v1207 int32
	_ = v1207
	var v1209 int32
	_ = v1209
	var v1217 int32
	_ = v1217
	var v1227 int32
	_ = v1227
	var v1229 int32
	_ = v1229
	var v1232 int32
	_ = v1232
	var v1237 int32
	_ = v1237
	var v1242 int32
	_ = v1242
	var v1245 int32
	_ = v1245
	var v1248 int32
	_ = v1248
	var v1259 int32
	_ = v1259
	var v1275 int32
	_ = v1275
	var v1292 int32
	_ = v1292
	var v1297 int32
	_ = v1297
	var v1298 int32
	_ = v1298
	var v1301 int32
	_ = v1301
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	v9 = m.G0
	v11 = v9 - int32(176)
	m.G0 = v11
	v13 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	if v13 == l2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(176)
	return l1
L2:
	;
	v16 = int32(1)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	v20 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, float64(0), v16, v18, v16)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v24 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 128, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 136, 4))) = v11 + int32(140)
	v30 = v11 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v30
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 72, 4))) = v24
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 4))) = v11 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v24
	v39 = m.G1
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39+int32(372))), 0, 4)))
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	goto L1
L7:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 2264, 4)))
	v44 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	v45 = l2 - v44
	v47 = v11 + int32(120)
	v48 = int32(0)
	v57 = int64(base.Ui64(v45) >> (uint(int64(63)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))) = uint8(v57)
	if v45 < int64(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	if v424&int32(30) != 0 {
		goto L77
	} else {
		goto L78
	}
L9:
	;
	v409 = base.I64_div_u_s(v401, int64(1000000000))
	v412 = v409*int64(3294967296) + v401
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v398-int32(4))), 0, 4))) = uint32(v412)
	v424 = v69
	goto L8
L10:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	v389 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 0, 4))) = v389
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 12, 1))) = uint8(v389)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 8))) = int64(1)
	v424 = v389
	goto L8
L11:
	;
	v424 = v385
	goto L8
L12:
	;
	if v45 == int64(-9223372036854775807-1) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v45 == int64(0) {
		goto L10
	} else {
		goto L52
	}
L15:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v64 <= int32(2) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v126 = int32(1)
	v128 = int64(0) - v45
	if base.Ui64(int64(1000000000)) <= base.Ui64(v128) {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	v68 = v64
	v69 = int32(2)
	goto L20
L19:
	;
	v68 = int32(3)
	v69 = v48
	goto L20
L20:
	;
	v70 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = v70
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v68*int32(9) - int32(8)
	if v68 == v70 {
		v385 = v69
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v80 = v68 << (uint(int32(2)) % 32)
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	if v68 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v398 = v81 + v80
	v401 = int64(-9223372036854775807 - 1)
	goto L9
L23:
	;
	goto L24
L24:
	;
	v96 = v81 + v80 - int32(8)
	v99 = int64(-9223372036854775807 - 1)
	v100 = v68 & int32(-2)
	goto L25
L25:
	;
	v105 = base.I64_div_u_s(v99, int64(1000000000000000000))
	v106 = int64(3294967296)
	v109 = base.I64_div_u_s(v99, int64(1000000000))
	v110 = v105*v106 + v109
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 4))) = uint32(v110)
	v116 = v99 + v109*v106
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96+int32(4))), 0, 4))) = uint32(v116)
	v119 = v96 - int32(8)
	v121 = v100 - int32(2)
	if v121 != 0 {
		v96 = v119
		v99 = v105
		v100 = v121
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v68&int32(1) == int32(0) {
		v385 = v69
		goto L11
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v398 = v119 + int32(8)
	v401 = v105
	goto L9
L29:
	;
	v134 = v126
	v135 = v128
	goto L32
L30:
	;
	v150 = v126
	v151 = v128
	goto L31
L31:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v157 < v150 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v142 = base.I64_div_u_s(v135, int64(1000000000))
	v144 = v134 + int32(1)
	if base.Ui64(int64(999999999999999999)) < base.Ui64(v135) {
		v134 = v144
		v135 = v142
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v150 = v144
	v151 = v142
	goto L31
L34:
	;
	goto L33
L35:
	;
	v160 = v157
	v161 = int32(2)
	goto L37
L36:
	;
	v160 = v150
	v161 = v48
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(0)
	v164 = int32(9)
	v167 = v160*v164 - v164
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v167
	if v151 != int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v173 = v167
	v175 = v151
	goto L41
L39:
	;
	goto L40
L40:
	;
	if v160 == int32(0) {
		v385 = v161
		goto L11
	} else {
		goto L44
	}
L41:
	;
	v182 = v173 + int32(1)
	v186 = base.I64_div_u_s(v175, int64(10))
	if base.Ui64(int64(9)) < base.Ui64(v175) {
		v173 = v182
		v175 = v186
		goto L41
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v182
	goto L40
L43:
	;
	goto L42
L44:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	v203 = v200 + v160<<(uint(int32(2))%32)
	if v160&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v207 = v203 - int32(4)
	v209 = base.I64_div_u_s(v128, int64(1000000000))
	v212 = v209*int64(3294967296) - v45
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v207)), 0, 4))) = uint32(v212)
	v216 = v207
	v217 = v209
	v218 = v160 - int32(1)
	goto L47
L46:
	;
	v216 = v203
	v217 = v128
	v218 = v160
	goto L47
L47:
	;
	if v160 == int32(1) {
		v385 = v161
		goto L11
	} else {
		goto L48
	}
L48:
	;
	v225 = v216 - int32(8)
	v228 = v217
	v229 = v218
	goto L49
L49:
	;
	v234 = base.I64_div_u_s(v228, int64(1000000000))
	v236 = base.I64_div_u_s(v228, int64(1000000000000000000))
	v237 = int64(3294967296)
	v239 = v234 + v236*v237
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4))) = uint32(v239)
	v245 = v234*v237 + v228
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225+int32(4))), 0, 4))) = uint32(v245)
	v250 = v229 - int32(2)
	if v250 != 0 {
		v225 = v225 - int32(8)
		v228 = v236
		v229 = v250
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v385 = v161
	goto L11
L51:
	;
	goto L50
L52:
	;
	v253 = int32(1)
	if base.Ui64(int64(1000000000)) <= base.Ui64(v45) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v259 = v253
	v260 = v45
	goto L56
L54:
	;
	v275 = v253
	v276 = v45
	goto L55
L55:
	;
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 8, 4)))
	if v282 < v275 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v267 = base.I64_div_u_s(v260, int64(1000000000))
	v269 = v259 + int32(1)
	if base.Ui64(int64(999999999999999999)) < base.Ui64(v260) {
		v259 = v269
		v260 = v267
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v275 = v269
	v276 = v267
	goto L55
L58:
	;
	goto L57
L59:
	;
	v285 = v282
	v286 = int32(2)
	goto L61
L60:
	;
	v285 = v275
	v286 = v48
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 4, 4))) = int32(0)
	v289 = int32(9)
	v292 = v285*v289 - v289
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v292
	if v276 != int64(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v298 = v292
	v300 = v276
	goto L65
L63:
	;
	goto L64
L64:
	;
	if v285 == int32(0) {
		v385 = v286
		goto L11
	} else {
		goto L68
	}
L65:
	;
	v307 = v298 + int32(1)
	v311 = base.I64_div_u_s(v300, int64(10))
	if base.Ui64(int64(9)) < base.Ui64(v300) {
		v298 = v307
		v300 = v311
		goto L65
	} else {
		goto L67
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 4))) = v307
	goto L64
L67:
	;
	goto L66
L68:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 4)))
	v328 = v325 + v285<<(uint(int32(2))%32)
	if v285&int32(1) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v285 == int32(1) {
		v385 = v286
		goto L11
	} else {
		goto L73
	}
L70:
	;
	v343 = v328
	v344 = v45
	v345 = v285
	goto L69
L71:
	;
	goto L72
L72:
	;
	v334 = v328 - int32(4)
	v336 = base.I64_div_u_s(v45, int64(1000000000))
	v339 = v336*int64(3294967296) + v45
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4))) = uint32(v339)
	v343 = v334
	v344 = v336
	v345 = v285 - int32(1)
	goto L69
L73:
	;
	v352 = v343 - int32(8)
	v354 = v344
	v356 = v345
	goto L74
L74:
	;
	v361 = base.I64_div_u_s(v354, int64(1000000000))
	v363 = base.I64_div_u_s(v354, int64(1000000000000000000))
	v364 = int64(3294967296)
	v366 = v361 + v363*v364
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 0, 4))) = uint32(v366)
	v372 = v361*v364 + v354
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352+int32(4))), 0, 4))) = uint32(v372)
	v377 = v356 - int32(2)
	if v377 != 0 {
		v352 = v352 - int32(8)
		v354 = v363
		v356 = v377
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v385 = v286
	goto L11
L76:
	;
	goto L75
L77:
	;
	v429 = F__Z25decimal_operation_resultsiPKcS0_(m, v424, int32(8953159), int32(8763149))
	mBase = m.M
	v430 = m.ExcPending
	if v430 != 0 {
		goto L5
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v432 = l0 + int32(496)
	v433 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v442 = F_do_div_mod(m, v432+v433*int32(56), v11+int32(120), v11-int32(-64), int32(0), v43)
	mBase = m.M
	goto L81
L80:
	;
	goto L79
L81:
	;
	if v442&int32(30) != 0 {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v447 = F__Z25decimal_operation_resultsiPKcS0_(m, v442, int32(8953159), int32(8763149))
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L5
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	if v442&int32(2) != 0 {
		goto L86
	} else {
		goto L87
	}
L85:
	;
	goto L84
L86:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 80, 4))) = v30
	v452 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 1))))
	v453 = int32(65)
	v454 = int32(0)
	v456 = v11 - int32(-64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 12, 1))) = uint8(v454)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 0, 4))) = v453
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 16, 4)))
	goto L92
L87:
	;
	goto L88
L88:
	;
	v650 = v11 - int32(-64)
	v652 = v11 + int32(8)
	v653 = int32(38)
	v654 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v658 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v432+v654*int32(56))), 4, 4)))
	v659 = v658 + v43
	if v653 <= v659 {
		goto L129
	} else {
		goto L130
	}
L89:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 76, 1))) = uint8(base.B2i32(v452 != int32(0)))
	goto L88
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v456)), 4, 4))) = v454
	goto L111
L92:
	;
	goto L93
L93:
	;
	v471 = int32(9)
	v472 = base.I32_div_u_s(v453, v471)
	v475 = v453 - v472*v471
	if v475&int32(65535) != 0 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v475&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 4))) = v482 - int32(1)
	v488 = v466 + int32(4)
	goto L96
L95:
	;
	v488 = v466
	goto L96
L96:
	;
	goto L98
L98:
	;
	goto L99
L99:
	;
	v494 = v472 - int32(1)
	if base.Ui32(v494) < base.Ui32(int32(3)) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	v531 = v523
	v535 = v527
	goto L108
L101:
	;
	v523 = v488
	v527 = v472
	goto L100
L102:
	;
	goto L103
L103:
	;
	v500 = v494&int32(65535) + int32(1)
	v502 = v500 & int32(131068)
	v510 = v488
	v512 = v502
	goto L104
L104:
	;
	v515, v515__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v510, int32(0), v515, v515__h)
	v521 = v512 - int32(4)
	if v521 != 0 {
		v510 = v510 + int32(16)
		v512 = v521
		goto L104
	} else {
		goto L106
	}
L105:
	;
	if v502 == v500 {
		goto L90
	} else {
		goto L107
	}
L106:
	;
	goto L105
L107:
	;
	v523 = v488 + v502<<(uint(int32(2))%32)
	v527 = v472 - v502
	goto L100
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v531)), 0, 4))) = int32(999999999)
	v544 = v535 - int32(1)
	if v544&int32(65535) != 0 {
		v531 = v531 + int32(4)
		v535 = v544
		goto L108
	} else {
		goto L110
	}
L109:
	;
	goto L90
L110:
	;
	goto L109
L111:
	;
	goto L89
L129:
	;
	v662 = v653
	goto L131
L130:
	;
	v662 = v659
	goto L131
L131:
	;
	v664 = int32(0)
	if v664 < v662 {
		goto L133
	} else {
		goto L134
	}
L132:
	;
	if v1292&int32(30) != 0 {
		goto L272
	} else {
		goto L273
	}
L133:
	;
	v680 = base.I32_div_u_s(v662+int32(8), int32(9))
	v687 = v680
	goto L135
L134:
	;
	v681 = int32(0)
	v685 = base.I32_div_u_s(v681-v662, int32(9))
	v687 = v681 - v685
	goto L135
L135:
	;
	v689 = int32(0)
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 0, 4)))
	if v689 < v690 {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v693 = int32(8)
	goto L138
L137:
	;
	v693 = v689
	goto L138
L138:
	;
	v696 = base.I32_div_s(v693+v690, int32(9))
	v698 = int32(0)
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 4, 4)))
	if v698 < v699 {
		goto L139
	} else {
		goto L140
	}
L139:
	;
	v702 = int32(8)
	goto L141
L140:
	;
	v702 = v698
	goto L141
L141:
	;
	v705 = base.I32_div_s(v702+v699, int32(9))
	v706 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 8, 4)))
	switch int32(2) {
	case 0:
		goto L143
	default:
		v717 = int32(5)
		goto L142
	case 3:
		goto L145
	case 4:
		goto L144
	}
L142:
	;
	v718 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	v719 = v687 + v696
	if v706 < v719 {
		goto L152
	} else {
		goto L153
	}
L143:
	;
	v717 = int32(10)
	goto L142
L144:
	;
	v714 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 12, 1))))
	if v714 != 0 {
		goto L149
	} else {
		goto L150
	}
L145:
	;
	v710 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 12, 1))))
	if v710 != 0 {
		goto L146
	} else {
		goto L147
	}
L146:
	;
	v711 = int32(10)
	goto L148
L147:
	;
	v711 = int32(0)
	goto L148
L148:
	;
	v717 = v711
	goto L142
L149:
	;
	v715 = int32(0)
	goto L151
L150:
	;
	v715 = int32(10)
	goto L151
L151:
	;
	v717 = v715
	goto L142
L152:
	;
	v722 = v706 - v696
	v725 = v722 * int32(9)
	v726 = v722
	v727 = int32(1)
	goto L154
L153:
	;
	v725 = v662
	v726 = v687
	v727 = v664
	goto L154
L154:
	;
	if v725+v690 < int32(0) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v731 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v718)), 0, 4))) = v731
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 1))) = uint8(v731)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 8))) = int64(1)
	v1292 = v731
	goto L132
L156:
	;
	goto L157
L157:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 16, 4)))
	if v650 != v652 {
		goto L158
	} else {
		goto L159
	}
L158:
	;
	if v726 < v705 {
		goto L162
	} else {
		goto L163
	}
L159:
	;
	v806 = v718
	v807 = v738
	goto L160
L160:
	;
	if v705 < v726 {
		goto L176
	} else {
		goto L177
	}
L161:
	;
	v794 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 1))) = uint8(v794)
	if v696 < v706 {
		goto L171
	} else {
		goto L172
	}
L162:
	;
	v741 = v705
	goto L164
L163:
	;
	v741 = v726
	goto L164
L164:
	;
	v744 = (v696 + v741) << (uint(int32(2)) % 32)
	if v744 <= int32(0) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v784 = v718
	v785 = v718
	goto L161
L166:
	;
	goto L167
L167:
	;
	v747 = int32(2)
	v760 = v696<<(uint(v747)%32) + v741<<(uint(v747)%32) + v718 - int32(4)
	v761 = v738 + v744
	goto L168
L168:
	;
	v771 = int32(4)
	v772 = v761 - v771
	v773 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v772)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v760)), 0, 4))) = v773
	if base.Ui32(v738) < base.Ui32(v772) {
		v760 = v760 - v771
		v761 = v772
		goto L168
	} else {
		goto L170
	}
L169:
	;
	v778 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	v784 = v778
	v785 = v778
	goto L161
L170:
	;
	goto L169
L171:
	;
	v797 = v696
	goto L173
L172:
	;
	v797 = v706
	goto L173
L173:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4))) = v797 * int32(9)
	v806 = v784
	v807 = v785
	goto L160
L174:
	;
	v1292 = v1275
	goto L132
L175:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4))) = v1248
	v1275 = v1259
	goto L174
L176:
	;
	if v706 < v719 {
		goto L179
	} else {
		goto L180
	}
L177:
	;
	goto L178
L178:
	;
	v833 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650)), 4, 4)))
	if v833 <= v725 {
		v1248 = v725
		v1259 = v727
		goto L175
	} else {
		goto L183
	}
L179:
	;
	v818 = v706
	goto L181
L180:
	;
	v818 = v719
	goto L181
L181:
	;
	v822 = (v818 - (v696 + v705)) << (uint(int32(2)) % 32)
	if v822 == int32(0) {
		v1248 = v725
		v1259 = v727
		goto L175
	} else {
		goto L182
	}
L182:
	;
	v825 = int32(2)
	base.MemoryFill(m, v806+v696<<(uint(v825)%32)+v705<<(uint(v825)%32), int32(0), v822)
	v1248 = v725
	v1259 = v727
	goto L175
L183:
	;
	v835 = v726 + v696
	v839 = v835<<(uint(int32(2))%32) - int32(4)
	v840 = v806 + v839
	v842 = v726 * int32(9)
	if v842 == v725 {
		goto L187
	} else {
		goto L188
	}
L184:
	;
	if v1005 <= int32(999999999) {
		goto L215
	} else {
		goto L216
	}
L185:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v995 + int32(1)
	v999 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v1004 = v840
	v1005 = v999
	goto L184
L186:
	;
	if int32(0) < v835 {
		goto L185
	} else {
		goto L213
	}
L187:
	;
	v844 = v839 + v807
	switch v717 {
	case 0:
		goto L194
	default:
		goto L192
	case 5:
		goto L193
	}
L188:
	;
	goto L189
L189:
	;
	v924 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v925 = int32(2)
	v934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v842<<(uint(v925)%32)+(v725^int32(-1))<<(uint(v925)%32)+int32(16037152))), 0, 4)))
	v935 = base.I32_div_s(v924, v934)
	v936 = int32(10)
	v937 = base.I32_div_s(v935, v936)
	v940 = v935 - v937*v936
	if v717 < v940 {
		goto L207
	} else {
		goto L208
	}
L190:
	;
	v917 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v806)), 0, 4))) = v917
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 1))) = uint8(v917)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 8))) = int64(1)
	v1292 = v917
	goto L132
L191:
	;
	v916 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4)))
	v1004 = v840
	v1005 = v916
	goto L184
L192:
	;
	if v835 == int32(0) {
		goto L190
	} else {
		goto L205
	}
L193:
	;
	v870 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v844)), 4, 4)))
	if int32(599999999) < v870 {
		goto L186
	} else {
		goto L200
	}
L194:
	;
	v845 = v705 - v726
	if v845 <= int32(0) {
		goto L192
	} else {
		goto L195
	}
L195:
	;
	v857 = v844 + v845<<(uint(int32(2))%32)
	goto L196
L196:
	;
	v866 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v857)), 0, 4)))
	if v866 != 0 {
		goto L186
	} else {
		goto L198
	}
L197:
	;
	goto L192
L198:
	;
	v868 = v857 - int32(4)
	if base.Ui32(v844) < base.Ui32(v868) {
		v857 = v868
		goto L196
	} else {
		goto L199
	}
L199:
	;
	goto L197
L200:
	;
	if v870 < int32(500000000) {
		goto L192
	} else {
		goto L201
	}
L201:
	;
	goto L186
L205:
	;
	goto L191
L206:
	;
	v956 = (v954 - v940) * v934
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 0, 4))) = v956
	v1004 = v840
	v1005 = v956
	goto L184
L207:
	;
	v954 = v935 + int32(10)
	goto L206
L208:
	;
	if v717 != int32(5) {
		v954 = v935
		goto L206
	} else {
		goto L209
	}
L209:
	;
	if v940 != int32(5) {
		v954 = v935
		goto L206
	} else {
		goto L210
	}
L210:
	;
	goto L207
L213:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v840)), 4, 4))) = int32(1000000000)
	v978 = v840 + int32(4)
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v978)), 0, 4)))
	v1004 = v978
	v1005 = v979
	goto L184
L214:
	;
	if v705 <= v1185 {
		goto L256
	} else {
		goto L257
	}
L215:
	;
	v1017 = int32(2)
	v1023 = int32(8)
	v1029 = int32(-5) - v1004
	v1033 = v1004
	v1034 = v1004 + v835<<(uint(v1017)%32) - v696<<(uint(v1017)%32) + v1023
	v1035 = v1004 + v1023
	goto L218
L216:
	;
	goto L217
L217:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1004)), 0, 4))) = v1005 - int32(1000000000)
	v1088 = v1004 - int32(4)
	goto L231
L218:
	;
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1033)), 0, 4)))
	if v1044 != 0 {
		v1180 = v725
		v1182 = v1033
		v1185 = v726
		v1186 = v696
		v1191 = v727
		goto L214
	} else {
		goto L220
	}
L219:
	;
	v1055 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 12, 1))) = uint8(v1055)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4))) = int32(1)
	if v1055 < v725 {
		goto L222
	} else {
		goto L223
	}
L220:
	;
	v1045 = int32(4)
	v1046 = v1029 + v1045
	v1048 = v1035 - v1045
	v1050 = v1034 - v1045
	v1051 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	if v1033 != v1051 {
		v1029 = v1046
		v1033 = v1033 - v1045
		v1034 = v1050
		v1035 = v1048
		goto L218
	} else {
		goto L221
	}
L221:
	;
	goto L219
L222:
	;
	v1063 = v725
	goto L224
L223:
	;
	v1063 = v1055
	goto L224
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 4, 4))) = v1063
	if v726 < int32(0) {
		v1275 = v1055
		goto L174
	} else {
		goto L225
	}
L225:
	;
	if base.Ui32(v1048) < base.Ui32(v1050) {
		goto L226
	} else {
		goto L227
	}
L226:
	;
	v1068 = v1050
	goto L228
L227:
	;
	v1068 = v1048
	goto L228
L228:
	;
	v1073 = (v1068+v1046)&int32(-4) + int32(4)
	if v1073 == int32(0) {
		v1275 = v1055
		goto L174
	} else {
		goto L229
	}
L229:
	;
	v1076 = int32(0)
	base.MemoryFill(m, v1051, v1076, v1073)
	v1292 = v1076
	goto L132
L230:
	;
	v1116 = v726 - int32(1)
	v1117 = base.B2i32(v835 < v706)
	if v835 < v706 {
		goto L238
	} else {
		goto L239
	}
L231:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	if base.Ui32(v1088) < base.Ui32(v1099) {
		goto L230
	} else {
		goto L233
	}
L232:
	;
	v1180 = v725
	v1182 = v1110 + int32(4)
	v1185 = v726
	v1186 = v696
	v1191 = v727
	goto L214
L233:
	;
	v1103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4)))
	v1105 = base.B2i32(v1103 < int32(999999999))
	if v1103 < int32(999999999) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v1106 = int32(1)
	goto L236
L235:
	;
	v1106 = int32(-999999999)
	goto L236
L236:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1088)), 0, 4))) = v1106 + v1103
	v1110 = v1088 - int32(4)
	if v1105 == int32(0) {
		v1088 = v1110
		goto L231
	} else {
		goto L237
	}
L237:
	;
	goto L232
L238:
	;
	v1118 = v726
	goto L240
L239:
	;
	v1118 = v1116
	goto L240
L240:
	;
	v1119 = int32(0)
	if v1119 < v1118 {
		goto L241
	} else {
		goto L242
	}
L241:
	;
	v1122 = v1118
	goto L243
L242:
	;
	v1122 = v1119
	goto L243
L243:
	;
	v1123 = v696 + v1122
	v1126 = v1099 + v1123<<(uint(int32(2))%32)
	if int32(0) < v1123 {
		goto L244
	} else {
		goto L245
	}
L244:
	;
	v1135 = v1126
	goto L247
L245:
	;
	v1156 = v1126
	goto L246
L246:
	;
	if v835 < v706 {
		goto L250
	} else {
		goto L251
	}
L247:
	;
	v1147 = v1135 - int32(4)
	v1148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1147)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1135)), 0, 4))) = v1148
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	if base.Ui32(v1150) < base.Ui32(v1147) {
		v1135 = v1147
		goto L247
	} else {
		goto L249
	}
L248:
	;
	v1156 = v1147
	goto L246
L249:
	;
	goto L248
L250:
	;
	v1167 = v725
	goto L252
L251:
	;
	v1167 = v1116 * int32(9)
	goto L252
L252:
	;
	if v835 < v706 {
		goto L253
	} else {
		goto L254
	}
L253:
	;
	v1169 = v727
	goto L255
L254:
	;
	v1169 = int32(1)
	goto L255
L255:
	;
	v1170 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1156)), 0, 4))) = v1170
	v1172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4))) = v1172 + v1170
	v1180 = v1167
	v1182 = v1156
	v1185 = v1118
	v1186 = v696 + v1170
	v1191 = v1169
	goto L214
L256:
	;
	v1227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4)))
	v1229 = base.I32_rem_s(v1227, int32(9))
	if v1229 == int32(0) {
		goto L266
	} else {
		goto L267
	}
L257:
	;
	if v1180|v1186 != 0 {
		goto L258
	} else {
		goto L259
	}
L258:
	;
	v1197 = v1185 + v1186
	goto L260
L259:
	;
	v1197 = int32(1)
	goto L260
L260:
	;
	if v706 <= v1197 {
		goto L256
	} else {
		goto L261
	}
L261:
	;
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 16, 4)))
	v1200 = int32(2)
	v1201 = v1197 << (uint(v1200) % 32)
	v1202 = v1199 + v1201
	v1204 = v1202 + int32(4)
	v1207 = v706<<(uint(v1200)%32) + v1199
	if base.Ui32(v1207) < base.Ui32(v1204) {
		goto L262
	} else {
		goto L263
	}
L262:
	;
	v1209 = v1204
	goto L264
L263:
	;
	v1209 = v1207
	goto L264
L264:
	;
	v1217 = (v1209+(v1199^int32(-1))-v1201)&int32(-4) + int32(4)
	if v1217 == int32(0) {
		goto L256
	} else {
		goto L265
	}
L265:
	;
	base.MemoryFill(m, v1202, int32(0), v1217)
	goto L256
L266:
	;
	v1242 = int32(0)
	if v1242 < v1180 {
		goto L269
	} else {
		goto L270
	}
L267:
	;
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1182)), 0, 4)))
	v1237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1229<<(uint(int32(2))%32)+int32(16037152))), 0, 4)))
	if v1232 < v1237 {
		goto L266
	} else {
		goto L268
	}
L268:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v652)), 0, 4))) = v1227 + int32(1)
	goto L266
L269:
	;
	v1245 = v1180
	goto L271
L270:
	;
	v1245 = v1242
	goto L271
L271:
	;
	v1248 = v1245
	v1259 = v1191
	goto L175
L272:
	;
	v1297 = F__Z25decimal_operation_resultsiPKcS0_(m, v1292, int32(8953159), int32(8763149))
	mBase = m.M
	v1298 = m.ExcPending
	if v1298 != 0 {
		goto L5
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v1301 = int32(0)
	v1304 = F__ZNK10my_decimal16to_string_nativeEP6Stringjjcj(m, v11+int32(8), l1, v1301, v1301, int32(48))
	mBase = m.M
	v1305 = m.ExcPending
	if v1305 != 0 {
		goto L5
	} else {
		goto L276
	}
L275:
	;
	goto L274
L276:
	;
	goto L1
}
func F__ZN13field_decimal3stdEP6Stringy(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v63 int64
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v102 int32
	_ = v102
	var v105 int64
	_ = v105
	var v106 int32
	_ = v106
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v122 int64
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v134 int64
	_ = v134
	var v140 int32
	_ = v140
	var v141 int64
	_ = v141
	var v148 int64
	_ = v148
	var v150 int32
	_ = v150
	var v156 int32
	_ = v156
	var v157 int64
	_ = v157
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v170 int32
	_ = v170
	var v173 int32
	_ = v173
	var v179 int32
	_ = v179
	var v181 int64
	_ = v181
	var v188 int32
	_ = v188
	var v192 int64
	_ = v192
	var v206 int32
	_ = v206
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
	var v215 int64
	_ = v215
	var v218 int64
	_ = v218
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v224 int32
	_ = v224
	var v231 int32
	_ = v231
	var v234 int64
	_ = v234
	var v235 int32
	_ = v235
	var v240 int64
	_ = v240
	var v242 int64
	_ = v242
	var v243 int64
	_ = v243
	var v245 int64
	_ = v245
	var v251 int64
	_ = v251
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v265 int32
	_ = v265
	var v266 int64
	_ = v266
	var v273 int64
	_ = v273
	var v275 int32
	_ = v275
	var v281 int32
	_ = v281
	var v282 int64
	_ = v282
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v295 int32
	_ = v295
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v306 int64
	_ = v306
	var v313 int32
	_ = v313
	var v317 int64
	_ = v317
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v340 int32
	_ = v340
	var v342 int64
	_ = v342
	var v345 int64
	_ = v345
	var v349 int32
	_ = v349
	var v350 int64
	_ = v350
	var v351 int32
	_ = v351
	var v358 int32
	_ = v358
	var v360 int64
	_ = v360
	var v362 int32
	_ = v362
	var v367 int64
	_ = v367
	var v369 int64
	_ = v369
	var v370 int64
	_ = v370
	var v372 int64
	_ = v372
	var v378 int64
	_ = v378
	var v383 int32
	_ = v383
	var v391 int32
	_ = v391
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v404 int32
	_ = v404
	var v407 int64
	_ = v407
	var v415 int64
	_ = v415
	var v418 int64
	_ = v418
	var v430 int32
	_ = v430
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v437 int32
	_ = v437
	var v442 int32
	_ = v442
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v465 int32
	_ = v465
	var v468 int32
	_ = v468
	var v471 int32
	_ = v471
	var v474 int32
	_ = v474
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v489 int32
	_ = v489
	var v492 int32
	_ = v492
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v501 int32
	_ = v501
	var v504 int32
	_ = v504
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v527 int32
	_ = v527
	var v528 int32
	_ = v528
	var v529 int32
	_ = v529
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v548 int32
	_ = v548
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v570 int32
	_ = v570
	var v582 int32
	_ = v582
	var v590 int32
	_ = v590
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v620 int32
	_ = v620
	var v624 int32
	_ = v624
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v639 int32
	_ = v639
	var v642 int32
	_ = v642
	var v644 int32
	_ = v644
	var v645 int32
	_ = v645
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v658 int32
	_ = v658
	var v661 int32
	_ = v661
	var v672 int32
	_ = v672
	var v674 int32
	_ = v674
	var v678 int32
	_ = v678
	var v686 int32
	_ = v686
	var v688 int32
	_ = v688
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v710 int64
	_ = v710
	var v711 int64
	_ = v711
	var v712 int64
	_ = v712
	var v713 int64
	_ = v713
	var v714 int64
	_ = v714
	var v722 int32
	_ = v722
	var v723 int64
	_ = v723
	var v726 int64
	_ = v726
	var v730 int32
	_ = v730
	var v731 int64
	_ = v731
	var v740 int32
	_ = v740
	var v741 int32
	_ = v741
	var v742 int64
	_ = v742
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v748 int32
	_ = v748
	var v753 int32
	_ = v753
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v759 int64
	_ = v759
	var v761 int64
	_ = v761
	var v762 int64
	_ = v762
	var v765 int32
	_ = v765
	var v766 int64
	_ = v766
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v780 int32
	_ = v780
	var v781 int32
	_ = v781
	var v783 int32
	_ = v783
	var v784 int32
	_ = v784
	var v789 int32
	_ = v789
	var v794 int32
	_ = v794
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v847 int32
	_ = v847
	var v852 int32
	_ = v852
	var v875 int32
	_ = v875
	var v876 int32
	_ = v876
	var v879 int32
	_ = v879
	var v885 int32
	_ = v885
	var v907 int32
	_ = v907
	var v909 int32
	_ = v909
	var v911 int32
	_ = v911
	var v917 int32
	_ = v917
	var v921 int32
	_ = v921
	var v940 int32
	_ = v940
	var v941 int32
	_ = v941
	var v944 int32
	_ = v944
	var v947 int32
	_ = v947
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v957 int32
	_ = v957
	var v959 int32
	_ = v959
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v988 int32
	_ = v988
	var v990 int32
	_ = v990
	var v1016 int32
	_ = v1016
	var v1018 int32
	_ = v1018
	var v1024 int32
	_ = v1024
	var v1025 int32
	_ = v1025
	var v1026 int32
	_ = v1026
	var v1042 int32
	_ = v1042
	var v1043, v1043__h uint64
	_, _ = v1043, v1043__h
	var v1046 int32
	_ = v1046
	var v1051 int32
	_ = v1051
	var v1053 int32
	_ = v1053
	var v1054 int32
	_ = v1054
	var v1060 int32
	_ = v1060
	var v1077 int32
	_ = v1077
	var v1080 int32
	_ = v1080
	var v1081 int32
	_ = v1081
	var v1083 int32
	_ = v1083
	var v1101 int32
	_ = v1101
	var v1103 int32
	_ = v1103
	var v1104 int32
	_ = v1104
	var v1106 int32
	_ = v1106
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1110 int32
	_ = v1110
	var v1116 int32
	_ = v1116
	var v1132 int32
	_ = v1132
	var v1133 int32
	_ = v1133
	var v1139 int32
	_ = v1139
	var v1153 int32
	_ = v1153
	var v1155 int32
	_ = v1155
	var v1159 int32
	_ = v1159
	var v1161 int32
	_ = v1161
	var v1165 int32
	_ = v1165
	var v1167 int32
	_ = v1167
	var v1171 int32
	_ = v1171
	var v1173 int32
	_ = v1173
	var v1177 int32
	_ = v1177
	var v1179 int32
	_ = v1179
	var v1183 int32
	_ = v1183
	var v1185 int32
	_ = v1185
	var v1189 int32
	_ = v1189
	var v1191 int32
	_ = v1191
	var v1195 int32
	_ = v1195
	var v1197 int32
	_ = v1197
	var v1202 int32
	_ = v1202
	var v1228 int32
	_ = v1228
	var v1249 int32
	_ = v1249
	var v1250 int32
	_ = v1250
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1256 int32
	_ = v1256
	var v1258 int32
	_ = v1258
	var v1268 int32
	_ = v1268
	var v1273 int32
	_ = v1273
	var v1274 int32
	_ = v1274
	var v1277 int32
	_ = v1277
	var v1284 int32
	_ = v1284
	var v1290 int32
	_ = v1290
	var v1296 int32
	_ = v1296
	var v1302 int32
	_ = v1302
	var v1304 int32
	_ = v1304
	var v1312 int32
	_ = v1312
	var v1314 int32
	_ = v1314
	var v1317, v1317__h uint64
	_, _ = v1317, v1317__h
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1329 int32
	_ = v1329
	var v1333 int32
	_ = v1333
	var v1337 int32
	_ = v1337
	var v1346 int32
	_ = v1346
	var v1458 int32
	_ = v1458
	var v1463 int32
	_ = v1463
	var v1464 int32
	_ = v1464
	var v1468 int32
	_ = v1468
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1472 int32
	_ = v1472
	var v1482 int32
	_ = v1482
	var v1487 int32
	_ = v1487
	var v1488 int32
	_ = v1488
	var v1491 int32
	_ = v1491
	var v1498 int32
	_ = v1498
	var v1504 int32
	_ = v1504
	var v1510 int32
	_ = v1510
	var v1516 int32
	_ = v1516
	var v1518 int32
	_ = v1518
	var v1526 int32
	_ = v1526
	var v1528 int32
	_ = v1528
	var v1531, v1531__h uint64
	_, _ = v1531, v1531__h
	var v1537 int32
	_ = v1537
	var v1539 int32
	_ = v1539
	var v1543 int32
	_ = v1543
	var v1547 int32
	_ = v1547
	var v1551 int32
	_ = v1551
	var v1560 int32
	_ = v1560
	var v1665 int32
	_ = v1665
	var v1670 int32
	_ = v1670
	var v1672 int32
	_ = v1672
	var v1674 int32
	_ = v1674
	var v1675 int32
	_ = v1675
	var v1676 int32
	_ = v1676
	var v1678 int32
	_ = v1678
	var v1679 int32
	_ = v1679
	var v1680 int32
	_ = v1680
	var v1685 int32
	_ = v1685
	var v1686 int32
	_ = v1686
	var v1690 int32
	_ = v1690
	var v1691 int32
	_ = v1691
	var v1692 int32
	_ = v1692
	var v1694 int32
	_ = v1694
	var v1704 int32
	_ = v1704
	var v1709 int32
	_ = v1709
	var v1710 int32
	_ = v1710
	var v1713 int32
	_ = v1713
	var v1720 int32
	_ = v1720
	var v1726 int32
	_ = v1726
	var v1732 int32
	_ = v1732
	var v1738 int32
	_ = v1738
	var v1740 int32
	_ = v1740
	var v1748 int32
	_ = v1748
	var v1750 int32
	_ = v1750
	var v1753, v1753__h uint64
	_, _ = v1753, v1753__h
	var v1759 int32
	_ = v1759
	var v1761 int32
	_ = v1761
	var v1765 int32
	_ = v1765
	var v1769 int32
	_ = v1769
	var v1773 int32
	_ = v1773
	var v1782 int32
	_ = v1782
	var v1894 int32
	_ = v1894
	var v1899 int32
	_ = v1899
	var v1900 int32
	_ = v1900
	var v1904 int32
	_ = v1904
	var v1905 int32
	_ = v1905
	var v1906 int32
	_ = v1906
	var v1908 int32
	_ = v1908
	var v1918 int32
	_ = v1918
	var v1923 int32
	_ = v1923
	var v1924 int32
	_ = v1924
	var v1927 int32
	_ = v1927
	var v1934 int32
	_ = v1934
	var v1940 int32
	_ = v1940
	var v1946 int32
	_ = v1946
	var v1952 int32
	_ = v1952
	var v1954 int32
	_ = v1954
	var v1962 int32
	_ = v1962
	var v1964 int32
	_ = v1964
	var v1967, v1967__h uint64
	_, _ = v1967, v1967__h
	var v1973 int32
	_ = v1973
	var v1975 int32
	_ = v1975
	var v1979 int32
	_ = v1979
	var v1983 int32
	_ = v1983
	var v1987 int32
	_ = v1987
	var v1996 int32
	_ = v1996
	var v2105 int32
	_ = v2105
	var v2106 int32
	_ = v2106
	var v2107 float64
	_ = v2107
	var v2108 float64
	_ = v2108
	var v2112 float64
	_ = v2112
	var v2113 int32
	_ = v2113
	var v2114 int32
	_ = v2114
	var v2115 int32
	_ = v2115
	var v2116 int32
	_ = v2116
	var v2119 int32
	_ = v2119
	var v2121 int32
	_ = v2121
	var v2123 int32
	_ = v2123
	var v2124 int32
	_ = v2124
	v10 = m.G0
	v12 = v10 - int32(240)
	m.G0 = v12
	v14 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	if v14 == l2 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(240)
	return l1
L2:
	;
	v17 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	v21 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, float64(0), v17, v19, v17)
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v25 = int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 184, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 192, 4))) = v12 + int32(196)
	v31 = v12 + int32(140)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 128, 4))) = v25
	v36 = v12 + int32(84)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v36
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 72, 4))) = v25
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = v12 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4))) = v25
	v45 = m.G1
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(372))), 0, 4)))
	goto L7
L5:
	;
	return int32(0)
L6:
	;
	goto L1
L7:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2264, 4)))
	v50 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
	v51 = l2 - v50
	v53 = v12 + int32(176)
	v54 = int32(0)
	v63 = int64(base.Ui64(v51) >> (uint(int64(63)) % 64))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))) = uint8(v63)
	if v51 < int64(0) {
		goto L12
	} else {
		goto L13
	}
L8:
	;
	if v430&int32(30) != 0 {
		goto L77
	} else {
		goto L78
	}
L9:
	;
	v415 = base.I64_div_u_s(v407, int64(1000000000))
	v418 = v415*int64(3294967296) + v407
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v404-int32(4))), 0, 4))) = uint32(v418)
	v430 = v75
	goto L8
L10:
	;
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	v395 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4))) = v395
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 12, 1))) = uint8(v395)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 8))) = int64(1)
	v430 = v395
	goto L8
L11:
	;
	v430 = v391
	goto L8
L12:
	;
	if v51 == int64(-9223372036854775807-1) {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	goto L14
L14:
	;
	if v51 == int64(0) {
		goto L10
	} else {
		goto L52
	}
L15:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v70 <= int32(2) {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	goto L17
L17:
	;
	v132 = int32(1)
	v134 = int64(0) - v51
	if base.Ui64(int64(1000000000)) <= base.Ui64(v134) {
		goto L29
	} else {
		goto L30
	}
L18:
	;
	v74 = v70
	v75 = int32(2)
	goto L20
L19:
	;
	v74 = int32(3)
	v75 = v54
	goto L20
L20:
	;
	v76 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v74*int32(9) - int32(8)
	if v74 == v76 {
		v391 = v75
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v86 = v74 << (uint(int32(2)) % 32)
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	if v74 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v404 = v87 + v86
	v407 = int64(-9223372036854775807 - 1)
	goto L9
L23:
	;
	goto L24
L24:
	;
	v102 = v87 + v86 - int32(8)
	v105 = int64(-9223372036854775807 - 1)
	v106 = v74 & int32(-2)
	goto L25
L25:
	;
	v111 = base.I64_div_u_s(v105, int64(1000000000000000000))
	v112 = int64(3294967296)
	v115 = base.I64_div_u_s(v105, int64(1000000000))
	v116 = v111*v112 + v115
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 4))) = uint32(v116)
	v122 = v105 + v115*v112
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102+int32(4))), 0, 4))) = uint32(v122)
	v125 = v102 - int32(8)
	v127 = v106 - int32(2)
	if v127 != 0 {
		v102 = v125
		v105 = v111
		v106 = v127
		goto L25
	} else {
		goto L27
	}
L26:
	;
	if v74&int32(1) == int32(0) {
		v391 = v75
		goto L11
	} else {
		goto L28
	}
L27:
	;
	goto L26
L28:
	;
	v404 = v125 + int32(8)
	v407 = v111
	goto L9
L29:
	;
	v140 = v132
	v141 = v134
	goto L32
L30:
	;
	v156 = v132
	v157 = v134
	goto L31
L31:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v163 < v156 {
		goto L35
	} else {
		goto L36
	}
L32:
	;
	v148 = base.I64_div_u_s(v141, int64(1000000000))
	v150 = v140 + int32(1)
	if base.Ui64(int64(999999999999999999)) < base.Ui64(v141) {
		v140 = v150
		v141 = v148
		goto L32
	} else {
		goto L34
	}
L33:
	;
	v156 = v150
	v157 = v148
	goto L31
L34:
	;
	goto L33
L35:
	;
	v166 = v163
	v167 = int32(2)
	goto L37
L36:
	;
	v166 = v156
	v167 = v54
	goto L37
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = int32(0)
	v170 = int32(9)
	v173 = v166*v170 - v170
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v173
	if v157 != int64(0) {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	v179 = v173
	v181 = v157
	goto L41
L39:
	;
	goto L40
L40:
	;
	if v166 == int32(0) {
		v391 = v167
		goto L11
	} else {
		goto L44
	}
L41:
	;
	v188 = v179 + int32(1)
	v192 = base.I64_div_u_s(v181, int64(10))
	if base.Ui64(int64(9)) < base.Ui64(v181) {
		v179 = v188
		v181 = v192
		goto L41
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v188
	goto L40
L43:
	;
	goto L42
L44:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	v209 = v206 + v166<<(uint(int32(2))%32)
	if v166&int32(1) != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v213 = v209 - int32(4)
	v215 = base.I64_div_u_s(v134, int64(1000000000))
	v218 = v215*int64(3294967296) - v51
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 0, 4))) = uint32(v218)
	v222 = v213
	v223 = v215
	v224 = v166 - int32(1)
	goto L47
L46:
	;
	v222 = v209
	v223 = v134
	v224 = v166
	goto L47
L47:
	;
	if v166 == int32(1) {
		v391 = v167
		goto L11
	} else {
		goto L48
	}
L48:
	;
	v231 = v222 - int32(8)
	v234 = v223
	v235 = v224
	goto L49
L49:
	;
	v240 = base.I64_div_u_s(v234, int64(1000000000))
	v242 = base.I64_div_u_s(v234, int64(1000000000000000000))
	v243 = int64(3294967296)
	v245 = v240 + v242*v243
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 0, 4))) = uint32(v245)
	v251 = v240*v243 + v234
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231+int32(4))), 0, 4))) = uint32(v251)
	v256 = v235 - int32(2)
	if v256 != 0 {
		v231 = v231 - int32(8)
		v234 = v242
		v235 = v256
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v391 = v167
	goto L11
L51:
	;
	goto L50
L52:
	;
	v259 = int32(1)
	if base.Ui64(int64(1000000000)) <= base.Ui64(v51) {
		goto L53
	} else {
		goto L54
	}
L53:
	;
	v265 = v259
	v266 = v51
	goto L56
L54:
	;
	v281 = v259
	v282 = v51
	goto L55
L55:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	if v288 < v281 {
		goto L59
	} else {
		goto L60
	}
L56:
	;
	v273 = base.I64_div_u_s(v266, int64(1000000000))
	v275 = v265 + int32(1)
	if base.Ui64(int64(999999999999999999)) < base.Ui64(v266) {
		v265 = v275
		v266 = v273
		goto L56
	} else {
		goto L58
	}
L57:
	;
	v281 = v275
	v282 = v273
	goto L55
L58:
	;
	goto L57
L59:
	;
	v291 = v288
	v292 = int32(2)
	goto L61
L60:
	;
	v291 = v281
	v292 = v54
	goto L61
L61:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = int32(0)
	v295 = int32(9)
	v298 = v291*v295 - v295
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v298
	if v282 != int64(0) {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v304 = v298
	v306 = v282
	goto L65
L63:
	;
	goto L64
L64:
	;
	if v291 == int32(0) {
		v391 = v292
		goto L11
	} else {
		goto L68
	}
L65:
	;
	v313 = v304 + int32(1)
	v317 = base.I64_div_u_s(v306, int64(10))
	if base.Ui64(int64(9)) < base.Ui64(v306) {
		v304 = v313
		v306 = v317
		goto L65
	} else {
		goto L67
	}
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = v313
	goto L64
L67:
	;
	goto L66
L68:
	;
	v331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 16, 4)))
	v334 = v331 + v291<<(uint(int32(2))%32)
	if v291&int32(1) == int32(0) {
		goto L70
	} else {
		goto L71
	}
L69:
	;
	if v291 == int32(1) {
		v391 = v292
		goto L11
	} else {
		goto L73
	}
L70:
	;
	v349 = v334
	v350 = v51
	v351 = v291
	goto L69
L71:
	;
	goto L72
L72:
	;
	v340 = v334 - int32(4)
	v342 = base.I64_div_u_s(v51, int64(1000000000))
	v345 = v342*int64(3294967296) + v51
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v340)), 0, 4))) = uint32(v345)
	v349 = v340
	v350 = v342
	v351 = v291 - int32(1)
	goto L69
L73:
	;
	v358 = v349 - int32(8)
	v360 = v350
	v362 = v351
	goto L74
L74:
	;
	v367 = base.I64_div_u_s(v360, int64(1000000000))
	v369 = base.I64_div_u_s(v360, int64(1000000000000000000))
	v370 = int64(3294967296)
	v372 = v367 + v369*v370
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4))) = uint32(v372)
	v378 = v367*v370 + v360
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358+int32(4))), 0, 4))) = uint32(v378)
	v383 = v362 - int32(2)
	if v383 != 0 {
		v358 = v358 - int32(8)
		v360 = v369
		v362 = v383
		goto L74
	} else {
		goto L76
	}
L75:
	;
	v391 = v292
	goto L11
L76:
	;
	goto L75
L77:
	;
	v435 = F__Z25decimal_operation_resultsiPKcS0_(m, v430, int32(8953159), int32(8763149))
	mBase = m.M
	v436 = m.ExcPending
	if v436 != 0 {
		goto L5
	} else {
		goto L80
	}
L78:
	;
	goto L79
L79:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v442 = l0 + v437*int32(56) + int32(496)
	v444 = v12 - int32(-64)
	v445 = int32(0)
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	if v445 < v465 {
		goto L82
	} else {
		goto L83
	}
L80:
	;
	goto L79
L81:
	;
	if v1228&int32(30) != 0 {
		goto L215
	} else {
		goto L216
	}
L82:
	;
	v468 = int32(8)
	goto L84
L83:
	;
	v468 = v445
	goto L84
L84:
	;
	v471 = base.I32_div_s(v468+v465, int32(9))
	v474 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 16, 4)))
	v476 = int32(0)
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 0, 4)))
	if v476 < v477 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v480 = int32(8)
	goto L87
L86:
	;
	v480 = v476
	goto L87
L87:
	;
	v483 = base.I32_div_s(v480+v477, int32(9))
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 16, 4)))
	v488 = int32(0)
	v489 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 4, 4)))
	if v488 < v489 {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v492 = int32(8)
	goto L90
L89:
	;
	v492 = v488
	goto L90
L90:
	;
	v495 = base.I32_div_s(v492+v489, int32(9))
	v497 = int32(0)
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 4, 4)))
	if v497 < v498 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	v501 = int32(8)
	goto L93
L92:
	;
	v501 = v497
	goto L93
L93:
	;
	v504 = base.I32_div_s(v501+v498, int32(9))
	v505 = v495 + v504
	v507 = int32(0)
	v508 = v465 + v477
	if v507 < v508 {
		goto L94
	} else {
		goto L95
	}
L94:
	;
	v511 = int32(8)
	goto L96
L95:
	;
	v511 = v507
	goto L96
L96:
	;
	v514 = base.I32_div_s(v511+v508, int32(9))
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 8, 4)))
	v518 = base.B2i32(v514+v505 <= v516)
	if v514+v505 <= v516 {
		v524 = v514
		v525 = v505
		v526 = int32(0)
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v527 = v471<<(uint(int32(2))%32) + v474
	v528 = v483<<(uint(int32(2))%32) + v486
	v529 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 12, 1))))
	v530 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 1))) = uint8(base.B2i32(v529 != v530))
	v533 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 4, 4)))
	v534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v524 * int32(9)
	v538 = v534 + v533
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4))) = v538
	if v514+v505 <= v516 {
		v613 = v504
		v615 = v483
		v620 = v495
		v624 = v471
		goto L102
	} else {
		goto L103
	}
L98:
	;
	if v516 < v514 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v524 = v516
	v525 = int32(0)
	v526 = int32(2)
	goto L97
L100:
	;
	goto L101
L101:
	;
	v524 = v514
	v525 = v516 - v514
	v526 = int32(1)
	goto L97
L102:
	;
	v629 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	v632 = (v524 + v525) << (uint(int32(2)) % 32)
	if v632 != 0 {
		goto L125
	} else {
		goto L126
	}
L103:
	;
	v541 = v525 * int32(9)
	if v541 < v538 {
		goto L104
	} else {
		goto L105
	}
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4))) = v541
	goto L106
L105:
	;
	goto L106
L106:
	;
	if v524 < v514 {
		goto L107
	} else {
		goto L108
	}
L107:
	;
	v545 = v514 - v524
	v548 = int32(base.Ui32(v545) >> (uint(int32(1)) % 32))
	v551 = int32(0)
	v613 = v551
	v615 = v483 - v548
	v620 = v551
	v624 = v471 - v545 + v548
	goto L102
L108:
	;
	goto L109
L109:
	;
	if v505 <= v525 {
		v613 = v504
		v615 = v483
		v620 = v495
		v624 = v471
		goto L102
	} else {
		goto L110
	}
L110:
	;
	v554 = int32(4)
	v563 = v504
	v564 = v505
	v570 = v495
	goto L111
L111:
	;
	v582 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v528-v554+v563<<(uint(int32(2))%32))), 0, 4)))
	if v582 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L112:
	;
	v613 = v603
	v615 = v483
	v620 = v604
	v624 = v471
	goto L102
L113:
	;
	v606 = v564 - int32(1)
	if v525 < v606 {
		v563 = v603
		v564 = v606
		v570 = v604
		goto L111
	} else {
		goto L124
	}
L114:
	;
	v603 = v563 - int32(1)
	v604 = v570
	goto L113
L115:
	;
	goto L116
L116:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527-v554+v570<<(uint(int32(2))%32))), 0, 4)))
	if v590 == int32(0) {
		goto L117
	} else {
		goto L118
	}
L117:
	;
	v603 = v563
	v604 = v570 - int32(1)
	goto L113
L118:
	;
	if v570 < v563 {
		goto L119
	} else {
		goto L120
	}
L119:
	;
	v603 = v563 - int32(1)
	v604 = v570
	goto L113
L120:
	;
	goto L121
L121:
	;
	if v563 < v570 {
		goto L117
	} else {
		goto L122
	}
L122:
	;
	if v590 <= v582 {
		goto L117
	} else {
		goto L123
	}
L123:
	;
	v603 = v563 - int32(1)
	v604 = v570
	goto L113
L124:
	;
	goto L112
L125:
	;
	base.MemoryFill(m, v629, int32(0), v632)
	goto L127
L126:
	;
	goto L127
L127:
	;
	v635 = int32(2)
	v639 = v528 + v613<<(uint(v635)%32) - int32(4)
	v642 = v528 - v615<<(uint(v635)%32)
	if base.Ui32(v642) <= base.Ui32(v639) {
		goto L129
	} else {
		goto L130
	}
L128:
	;
	goto L81
L129:
	;
	v644 = int32(2)
	v645 = v624 << (uint(v644) % 32)
	v648 = v525 << (uint(v644) % 32)
	v650 = v524 << (uint(v644) % 32)
	v658 = v620 << (uint(v644) % 32)
	v661 = v527 + v658 - int32(4)
	v672 = v648 + (v629 + v650)
	v674 = v639
	v678 = v650 + v648 + v629 - int32(16)
	goto L132
L130:
	;
	goto L131
L131:
	;
	v875 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	v876 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 1))))
	if v876 == int32(0) {
		v921 = v875
		goto L174
	} else {
		goto L175
	}
L132:
	;
	if v658 <= int32(0)-v645 {
		goto L134
	} else {
		goto L135
	}
L133:
	;
	goto L131
L134:
	;
	v847 = int32(4)
	v852 = v674 - v847
	if base.Ui32(v642) <= base.Ui32(v852) {
		v672 = v672 - v847
		v674 = v852
		v678 = v678 - v847
		goto L132
	} else {
		goto L173
	}
L135:
	;
	v686 = int32(0)
	v688 = v686
	v691 = v686
	v692 = v678
	goto L136
L136:
	;
	v710 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v688+v661)), 0, 4))))
	v711 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v674)), 0, 4))))
	v712 = v710 * v711
	v713 = int64(1000000000)
	v714 = base.I64_div_s(v712, v713)
	v722 = v688 + v672 - int32(4)
	v723 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))))
	v726 = base.I64_extend32_s(v714*int64(3294967296)+v712) + (v723 + base.I64_extend_i32_s(v691))
	v730 = base.B2i32(int64(999999999) < v726)
	if int64(999999999) < v726 {
		goto L138
	} else {
		goto L139
	}
L137:
	;
	if v746 == int32(0) {
		goto L134
	} else {
		goto L148
	}
L138:
	;
	v731 = v726 - v713
	goto L140
L139:
	;
	v731 = v726
	goto L140
L140:
	;
	if int64(1000000000) <= v731 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	if int64(999999999) < v726 {
		goto L144
	} else {
		goto L145
	}
L142:
	;
	v741 = v730
	v742 = v731
	goto L143
L143:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v722)), 0, 4))) = uint32(v742)
	v744 = int32(4)
	v746 = v741 + base.I32_wrap_i64(v714)
	v748 = v688 - v744
	if base.Ui32(v527-v645) <= base.Ui32(v661+v748) {
		v688 = v748
		v691 = v746
		v692 = v692 - v744
		goto L136
	} else {
		goto L147
	}
L144:
	;
	v740 = int32(2)
	goto L146
L145:
	;
	v740 = int32(1)
	goto L146
L146:
	;
	v741 = v740
	v742 = v731 - int64(1000000000)
	goto L143
L147:
	;
	goto L137
L148:
	;
	v753 = int32(2)
	v754 = v748 + v672
	v756 = v754 - int32(4)
	v757 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	if base.Ui32(v756) < base.Ui32(v757) {
		v1228 = v753
		goto L128
	} else {
		goto L149
	}
L149:
	;
	v759 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4))))
	v761 = v759 + base.I64_extend_i32_s(v746)
	v762 = int64(1000000000)
	v765 = base.B2i32(v761 < v762)
	if v761 < v762 {
		goto L151
	} else {
		goto L152
	}
L150:
	;
	v780 = v754 - int32(8)
	v781 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	if base.Ui32(v780) < base.Ui32(v781) {
		v1228 = v753
		goto L128
	} else {
		goto L161
	}
L151:
	;
	v766 = v761
	goto L153
L152:
	;
	v766 = v761 - v762
	goto L153
L153:
	;
	if int64(1000000000) <= v766 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4))) = base.I32_wrap_i64(v766) - int32(1000000000)
	if v761 < v762 {
		goto L157
	} else {
		goto L158
	}
L155:
	;
	goto L156
L156:
	;
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756)), 0, 4))) = uint32(v766)
	if v761 < v762 {
		goto L134
	} else {
		goto L160
	}
L157:
	;
	v775 = int32(1)
	goto L159
L158:
	;
	v775 = int32(2)
	goto L159
L159:
	;
	v778 = v775
	goto L150
L160:
	;
	v778 = int32(1)
	goto L150
L161:
	;
	v783 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4)))
	v784 = v783 + v778
	if int32(999999999) < v784 {
		goto L162
	} else {
		goto L163
	}
L162:
	;
	v789 = v784 - int32(1000000000)
	goto L164
L163:
	;
	v789 = v784
	goto L164
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v780)), 0, 4))) = v789
	if v784 < int32(1000000000) {
		goto L134
	} else {
		goto L165
	}
L165:
	;
	v794 = v692
	goto L166
L166:
	;
	v814 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	if base.Ui32(v794) < base.Ui32(v814) {
		v1228 = v753
		goto L128
	} else {
		goto L168
	}
L167:
	;
	goto L134
L168:
	;
	v816 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4)))
	v820 = base.B2i32(int32(999999998) < v816)
	if int32(999999998) < v816 {
		goto L169
	} else {
		goto L170
	}
L169:
	;
	v821 = int32(-999999999)
	goto L171
L170:
	;
	v821 = int32(1)
	goto L171
L171:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v794)), 0, 4))) = v816 + v821
	if int32(999999998) < v816 {
		v794 = v794 - int32(4)
		goto L166
	} else {
		goto L172
	}
L172:
	;
	goto L167
L173:
	;
	goto L133
L174:
	;
	v940 = int32(0)
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 4, 4)))
	if v940 < v941 {
		goto L180
	} else {
		goto L181
	}
L175:
	;
	v879 = int32(2)
	v885 = int32(0)
	goto L176
L176:
	;
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v885+v875)), 0, 4)))
	if v907 != 0 {
		v921 = v875
		goto L174
	} else {
		goto L178
	}
L177:
	;
	v911 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v875)), 0, 4))) = v911
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 12, 1))) = uint8(v911)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 8))) = int64(1)
	v917 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 16, 4)))
	v921 = v917
	goto L174
L178:
	;
	v909 = v885 + int32(4)
	if v524<<(uint(v879)%32)+v525<<(uint(v879)%32) != v909 {
		v885 = v909
		goto L176
	} else {
		goto L179
	}
L179:
	;
	goto L177
L180:
	;
	v944 = int32(8)
	goto L182
L181:
	;
	v944 = v940
	goto L182
L182:
	;
	v947 = base.I32_div_s(v944+v941, int32(9))
	v948 = v947 + v524
	v949 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 0, 4)))
	if v949 != 0 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if base.Ui32(v988) <= base.Ui32(v921) {
		goto L194
	} else {
		goto L195
	}
L184:
	;
	v988 = v921
	v990 = v948
	goto L183
L185:
	;
	goto L186
L186:
	;
	v950 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4)))
	if v950 < int32(10) {
		goto L187
	} else {
		goto L188
	}
L187:
	;
	v988 = v921
	v990 = v948
	goto L183
L188:
	;
	goto L189
L189:
	;
	v953 = v950
	v957 = v921
	v959 = v948
	goto L190
L190:
	;
	v975 = v953 - int32(9)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v444)), 0, 4))) = v975
	v978 = v959 - int32(1)
	v980 = v957 + int32(4)
	v981 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v980)), 0, 4)))
	if v981 != 0 {
		v988 = v980
		v990 = v978
		goto L183
	} else {
		goto L192
	}
L191:
	;
	v988 = v980
	v990 = v978
	goto L183
L192:
	;
	if int32(18) < v953 {
		v953 = v975
		v957 = v980
		v959 = v978
		goto L190
	} else {
		goto L193
	}
L193:
	;
	goto L191
L194:
	;
	v1228 = v526
	goto L128
L195:
	;
	if v990 == int32(0) {
		goto L194
	} else {
		goto L196
	}
L196:
	;
	if base.Ui32(v990) < base.Ui32(int32(4)) {
		goto L198
	} else {
		goto L199
	}
L197:
	;
	v1077 = v1060 & int32(7)
	if v1077 != 0 {
		goto L205
	} else {
		goto L206
	}
L198:
	;
	v1053 = v921
	v1054 = v988
	v1060 = v990
	goto L197
L199:
	;
	if base.Ui32(int32(-16)) < base.Ui32(v988-v921) {
		goto L198
	} else {
		goto L200
	}
L200:
	;
	v1016 = v990 & int32(-4)
	v1018 = v1016 << (uint(int32(2)) % 32)
	v1024 = v921
	v1025 = v988
	v1026 = v1016
	goto L201
L201:
	;
	v1042 = int32(0)
	base.Simd_p_fx0(m, v1025, v1024)
	v1046 = int32(16)
	v1051 = v1026 - int32(4)
	if v1051 != 0 {
		v1024 = v1024 + v1046
		v1025 = v1025 + v1046
		v1026 = v1051
		goto L201
	} else {
		goto L203
	}
L202:
	;
	if v990 == v1016 {
		goto L194
	} else {
		goto L204
	}
L203:
	;
	goto L202
L204:
	;
	v1053 = v1018 + v921
	v1054 = v988 + v1018
	v1060 = v990 & int32(3)
	goto L197
L205:
	;
	v1080 = v1053
	v1081 = v1054
	v1083 = v1077
	goto L208
L206:
	;
	v1109 = v1053
	v1110 = v1054
	v1116 = v1060
	goto L207
L207:
	;
	if base.Ui32(v1060-int32(1)) < base.Ui32(int32(7)) {
		goto L194
	} else {
		goto L211
	}
L208:
	;
	v1101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1080)), 0, 4))) = v1101
	v1103 = int32(4)
	v1104 = v1081 + v1103
	v1106 = v1080 + v1103
	v1108 = v1083 - int32(1)
	if v1108 != 0 {
		v1080 = v1106
		v1081 = v1104
		v1083 = v1108
		goto L208
	} else {
		goto L210
	}
L209:
	;
	v1109 = v1106
	v1110 = v1104
	v1116 = v1060 & int32(-8)
	goto L207
L210:
	;
	goto L209
L211:
	;
	v1132 = v1109
	v1133 = v1110
	v1139 = v1116
	goto L212
L212:
	;
	v1153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132)), 0, 4))) = v1153
	v1155 = int32(4)
	v1159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1155)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1155)), 0, 4))) = v1159
	v1161 = int32(8)
	v1165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1161)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1161)), 0, 4))) = v1165
	v1167 = int32(12)
	v1171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1167)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1167)), 0, 4))) = v1171
	v1173 = int32(16)
	v1177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1173)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1173)), 0, 4))) = v1177
	v1179 = int32(20)
	v1183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1179)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1179)), 0, 4))) = v1183
	v1185 = int32(24)
	v1189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1185)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1185)), 0, 4))) = v1189
	v1191 = int32(28)
	v1195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1191)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1132+v1191)), 0, 4))) = v1195
	v1197 = int32(32)
	v1202 = v1139 - v1161
	if v1202 != 0 {
		v1132 = v1132 + v1197
		v1133 = v1133 + v1197
		v1139 = v1202
		goto L212
	} else {
		goto L214
	}
L213:
	;
	goto L194
L214:
	;
	goto L213
L215:
	;
	v1249 = F__Z25decimal_operation_resultsiPKcS0_(m, v1228, int32(8953159), int32(8763149))
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L5
	} else {
		goto L218
	}
L216:
	;
	goto L217
L217:
	;
	if v1228&int32(2) != 0 {
		goto L219
	} else {
		goto L220
	}
L218:
	;
	goto L217
L219:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v36
	v1254 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))))
	v1255 = int32(65)
	v1256 = int32(0)
	v1258 = v12 - int32(-64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 12, 1))) = uint8(v1256)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 0, 4))) = v1255
	v1268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 16, 4)))
	goto L225
L220:
	;
	goto L221
L221:
	;
	v1458 = F_do_div_mod(m, v12-int32(-64), v12+int32(176), v12+int32(120), int32(0), v49)
	mBase = m.M
	goto L262
L222:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(base.B2i32(v1254 != int32(0)))
	goto L221
L223:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1258)), 4, 4))) = v1256
	goto L244
L225:
	;
	goto L226
L226:
	;
	v1273 = int32(9)
	v1274 = base.I32_div_u_s(v1255, v1273)
	v1277 = v1255 - v1274*v1273
	if v1277&int32(65535) != 0 {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v1284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1277&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1268)), 0, 4))) = v1284 - int32(1)
	v1290 = v1268 + int32(4)
	goto L229
L228:
	;
	v1290 = v1268
	goto L229
L229:
	;
	goto L231
L231:
	;
	goto L232
L232:
	;
	v1296 = v1274 - int32(1)
	if base.Ui32(v1296) < base.Ui32(int32(3)) {
		goto L234
	} else {
		goto L235
	}
L233:
	;
	v1333 = v1325
	v1337 = v1329
	goto L241
L234:
	;
	v1325 = v1290
	v1329 = v1274
	goto L233
L235:
	;
	goto L236
L236:
	;
	v1302 = v1296&int32(65535) + int32(1)
	v1304 = v1302 & int32(131068)
	v1312 = v1290
	v1314 = v1304
	goto L237
L237:
	;
	v1317, v1317__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1312, int32(0), v1317, v1317__h)
	v1323 = v1314 - int32(4)
	if v1323 != 0 {
		v1312 = v1312 + int32(16)
		v1314 = v1323
		goto L237
	} else {
		goto L239
	}
L238:
	;
	if v1304 == v1302 {
		goto L223
	} else {
		goto L240
	}
L239:
	;
	goto L238
L240:
	;
	v1325 = v1290 + v1304<<(uint(int32(2))%32)
	v1329 = v1274 - v1304
	goto L233
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1333)), 0, 4))) = int32(999999999)
	v1346 = v1337 - int32(1)
	if v1346&int32(65535) != 0 {
		v1333 = v1333 + int32(4)
		v1337 = v1346
		goto L241
	} else {
		goto L243
	}
L242:
	;
	goto L223
L243:
	;
	goto L242
L244:
	;
	goto L222
L262:
	;
	if v1458&int32(30) != 0 {
		goto L263
	} else {
		goto L264
	}
L263:
	;
	v1463 = F__Z25decimal_operation_resultsiPKcS0_(m, v1458, int32(8953159), int32(8763149))
	mBase = m.M
	v1464 = m.ExcPending
	if v1464 != 0 {
		goto L5
	} else {
		goto L266
	}
L264:
	;
	goto L265
L265:
	;
	if v1458&int32(2) != 0 {
		goto L267
	} else {
		goto L268
	}
L266:
	;
	goto L265
L267:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v31
	v1468 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 1))))
	v1469 = int32(65)
	v1470 = int32(0)
	v1472 = v12 + int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 12, 1))) = uint8(v1470)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 0, 4))) = v1469
	v1482 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 16, 4)))
	goto L273
L268:
	;
	goto L269
L269:
	;
	v1665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 720, 4)))
	v1670 = l0 + v1665*int32(56) + int32(608)
	v1672 = v12 + int32(120)
	v1674 = v12 - int32(-64)
	v1675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1670)), 12, 1))))
	v1676 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1672)), 12, 1))))
	if v1675 == v1676 {
		goto L311
	} else {
		goto L312
	}
L270:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 1))) = uint8(base.B2i32(v1468 != int32(0)))
	goto L269
L271:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1472)), 4, 4))) = v1470
	goto L292
L273:
	;
	goto L274
L274:
	;
	v1487 = int32(9)
	v1488 = base.I32_div_u_s(v1469, v1487)
	v1491 = v1469 - v1488*v1487
	if v1491&int32(65535) != 0 {
		goto L275
	} else {
		goto L276
	}
L275:
	;
	v1498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1491&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1482)), 0, 4))) = v1498 - int32(1)
	v1504 = v1482 + int32(4)
	goto L277
L276:
	;
	v1504 = v1482
	goto L277
L277:
	;
	goto L279
L279:
	;
	goto L280
L280:
	;
	v1510 = v1488 - int32(1)
	if base.Ui32(v1510) < base.Ui32(int32(3)) {
		goto L282
	} else {
		goto L283
	}
L281:
	;
	v1547 = v1539
	v1551 = v1543
	goto L289
L282:
	;
	v1539 = v1504
	v1543 = v1488
	goto L281
L283:
	;
	goto L284
L284:
	;
	v1516 = v1510&int32(65535) + int32(1)
	v1518 = v1516 & int32(131068)
	v1526 = v1504
	v1528 = v1518
	goto L285
L285:
	;
	v1531, v1531__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1526, int32(0), v1531, v1531__h)
	v1537 = v1528 - int32(4)
	if v1537 != 0 {
		v1526 = v1526 + int32(16)
		v1528 = v1537
		goto L285
	} else {
		goto L287
	}
L286:
	;
	if v1518 == v1516 {
		goto L271
	} else {
		goto L288
	}
L287:
	;
	goto L286
L288:
	;
	v1539 = v1504 + v1518<<(uint(int32(2))%32)
	v1543 = v1488 - v1518
	goto L281
L289:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1547)), 0, 4))) = int32(999999999)
	v1560 = v1551 - int32(1)
	if v1560&int32(65535) != 0 {
		v1547 = v1547 + int32(4)
		v1551 = v1560
		goto L289
	} else {
		goto L291
	}
L290:
	;
	goto L271
L291:
	;
	goto L290
L292:
	;
	goto L270
L310:
	;
	if v1680&int32(30) != 0 {
		goto L314
	} else {
		goto L315
	}
L311:
	;
	v1678 = F_do_sub(m, v1670, v1672, v1674)
	mBase = m.M
	v1680 = v1678
	goto L310
L312:
	;
	goto L313
L313:
	;
	v1679 = F_do_add(m, v1670, v1672, v1674)
	mBase = m.M
	v1680 = v1679
	goto L310
L314:
	;
	v1685 = F__Z25decimal_operation_resultsiPKcS0_(m, v1680, int32(8953159), int32(8763149))
	mBase = m.M
	v1686 = m.ExcPending
	if v1686 != 0 {
		goto L5
	} else {
		goto L317
	}
L315:
	;
	goto L316
L316:
	;
	if v1680&int32(2) != 0 {
		goto L318
	} else {
		goto L319
	}
L317:
	;
	goto L316
L318:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 80, 4))) = v36
	v1690 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))))
	v1691 = int32(65)
	v1692 = int32(0)
	v1694 = v12 - int32(-64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 12, 1))) = uint8(v1692)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 0, 4))) = v1691
	v1704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 16, 4)))
	goto L324
L319:
	;
	goto L320
L320:
	;
	v1894 = F_do_div_mod(m, v12-int32(-64), v12+int32(176), v12+int32(120), int32(0), v49)
	mBase = m.M
	goto L361
L321:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 1))) = uint8(base.B2i32(v1690 != int32(0)))
	goto L320
L322:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1694)), 4, 4))) = v1692
	goto L343
L324:
	;
	goto L325
L325:
	;
	v1709 = int32(9)
	v1710 = base.I32_div_u_s(v1691, v1709)
	v1713 = v1691 - v1710*v1709
	if v1713&int32(65535) != 0 {
		goto L326
	} else {
		goto L327
	}
L326:
	;
	v1720 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1713&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1704)), 0, 4))) = v1720 - int32(1)
	v1726 = v1704 + int32(4)
	goto L328
L327:
	;
	v1726 = v1704
	goto L328
L328:
	;
	goto L330
L330:
	;
	goto L331
L331:
	;
	v1732 = v1710 - int32(1)
	if base.Ui32(v1732) < base.Ui32(int32(3)) {
		goto L333
	} else {
		goto L334
	}
L332:
	;
	v1769 = v1761
	v1773 = v1765
	goto L340
L333:
	;
	v1761 = v1726
	v1765 = v1710
	goto L332
L334:
	;
	goto L335
L335:
	;
	v1738 = v1732&int32(65535) + int32(1)
	v1740 = v1738 & int32(131068)
	v1748 = v1726
	v1750 = v1740
	goto L336
L336:
	;
	v1753, v1753__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1748, int32(0), v1753, v1753__h)
	v1759 = v1750 - int32(4)
	if v1759 != 0 {
		v1748 = v1748 + int32(16)
		v1750 = v1759
		goto L336
	} else {
		goto L338
	}
L337:
	;
	if v1740 == v1738 {
		goto L322
	} else {
		goto L339
	}
L338:
	;
	goto L337
L339:
	;
	v1761 = v1726 + v1740<<(uint(int32(2))%32)
	v1765 = v1710 - v1740
	goto L332
L340:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1769)), 0, 4))) = int32(999999999)
	v1782 = v1773 - int32(1)
	if v1782&int32(65535) != 0 {
		v1769 = v1769 + int32(4)
		v1773 = v1782
		goto L340
	} else {
		goto L342
	}
L341:
	;
	goto L322
L342:
	;
	goto L341
L343:
	;
	goto L321
L361:
	;
	if v1894&int32(30) != 0 {
		goto L362
	} else {
		goto L363
	}
L362:
	;
	v1899 = F__Z25decimal_operation_resultsiPKcS0_(m, v1894, int32(8953159), int32(8763149))
	mBase = m.M
	v1900 = m.ExcPending
	if v1900 != 0 {
		goto L5
	} else {
		goto L365
	}
L363:
	;
	goto L364
L364:
	;
	if v1894&int32(2) != 0 {
		goto L366
	} else {
		goto L367
	}
L365:
	;
	goto L364
L366:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 136, 4))) = v31
	v1904 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 1))))
	v1905 = int32(65)
	v1906 = int32(0)
	v1908 = v12 + int32(120)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 12, 1))) = uint8(v1906)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 0, 4))) = v1905
	v1918 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 16, 4)))
	goto L372
L367:
	;
	goto L368
L368:
	;
	v2105 = F_decimal2double(m, v12+int32(120), v12+int32(232))
	mBase = m.M
	v2106 = m.ExcPending
	if v2106 != 0 {
		goto L5
	} else {
		goto L409
	}
L369:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 132, 1))) = uint8(base.B2i32(v1904 != int32(0)))
	goto L368
L370:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1908)), 4, 4))) = v1906
	goto L391
L372:
	;
	goto L373
L373:
	;
	v1923 = int32(9)
	v1924 = base.I32_div_u_s(v1905, v1923)
	v1927 = v1905 - v1924*v1923
	if v1927&int32(65535) != 0 {
		goto L374
	} else {
		goto L375
	}
L374:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1927&int32(65535)<<(uint(int32(2))%32))), 16037152, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1918)), 0, 4))) = v1934 - int32(1)
	v1940 = v1918 + int32(4)
	goto L376
L375:
	;
	v1940 = v1918
	goto L376
L376:
	;
	goto L378
L378:
	;
	goto L379
L379:
	;
	v1946 = v1924 - int32(1)
	if base.Ui32(v1946) < base.Ui32(int32(3)) {
		goto L381
	} else {
		goto L382
	}
L380:
	;
	v1983 = v1975
	v1987 = v1979
	goto L388
L381:
	;
	v1975 = v1940
	v1979 = v1924
	goto L380
L382:
	;
	goto L383
L383:
	;
	v1952 = v1946&int32(65535) + int32(1)
	v1954 = v1952 & int32(131068)
	v1962 = v1940
	v1964 = v1954
	goto L384
L384:
	;
	v1967, v1967__h = 0x3b9ac9ff3b9ac9ff, 0x3b9ac9ff3b9ac9ff
	base.Simd_p_v128_store(m, v1962, int32(0), v1967, v1967__h)
	v1973 = v1964 - int32(4)
	if v1973 != 0 {
		v1962 = v1962 + int32(16)
		v1964 = v1973
		goto L384
	} else {
		goto L386
	}
L385:
	;
	if v1954 == v1952 {
		goto L370
	} else {
		goto L387
	}
L386:
	;
	goto L385
L387:
	;
	v1975 = v1940 + v1954<<(uint(int32(2))%32)
	v1979 = v1924 - v1954
	goto L380
L388:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1983)), 0, 4))) = int32(999999999)
	v1996 = v1987 - int32(1)
	if v1996&int32(65535) != 0 {
		v1983 = v1983 + int32(4)
		v1987 = v1996
		goto L388
	} else {
		goto L390
	}
L389:
	;
	goto L370
L390:
	;
	goto L389
L391:
	;
	goto L369
L409:
	;
	v2107 = float64(0)
	v2108 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 232, 8)))
	if base.F64_le(v2108, v2107) != 0 {
		goto L410
	} else {
		goto L411
	}
L410:
	;
	v2112 = v2107
	goto L412
L411:
	;
	v2112 = base.F64_sqrt(v2108)
	goto L412
L412:
	;
	v2113 = int32(39)
	v2114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 376, 4)))
	v2115 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2114)), 8, 2))))
	v2116 = v49 + v2115
	if v2113 <= v2116 {
		goto L413
	} else {
		goto L414
	}
L413:
	;
	v2119 = v2113
	goto L415
L414:
	;
	v2119 = v2116
	goto L415
L415:
	;
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18521860, 0, 4)))
	v2123 = F__ZN6String18set_real_with_typeEdjPK15charset_info_st16my_gcvt_arg_type(m, l1, v2112, v2119, v2121, int32(1))
	mBase = m.M
	v2124 = m.ExcPending
	if v2124 != 0 {
		goto L5
	} else {
		goto L416
	}
L416:
	;
	goto L1
}
