package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GHASH(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int64
	_ = v27
	var v28 int64
	_ = v28
	var v30 int64
	_ = v30
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v98 int64
	_ = v98
	var v102 int64
	_ = v102
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v112 int32
	_ = v112
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v130 int32
	_ = v130
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v137 int64
	_ = v137
	var v140 int64
	_ = v140
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v146 int64
	_ = v146
	var v167 int64
	_ = v167
	var v170 int64
	_ = v170
	var v205 int64
	_ = v205
	var v209 int64
	_ = v209
	var v218 int64
	_ = v218
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v221 int64
	_ = v221
	var v222 int64
	_ = v222
	var v223 int32
	_ = v223
	var v232 int64
	_ = v232
	var v234 int64
	_ = v234
	var v236 int64
	_ = v236
	var v245 int64
	_ = v245
	var v247 int64
	_ = v247
	var v249 int64
	_ = v249
	var v251 int64
	_ = v251
	var v255 int32
	_ = v255
	var v264 int64
	_ = v264
	var __phi264 int64
	_ = __phi264
	var v265 int64
	_ = v265
	var __phi265 int64
	_ = __phi265
	var v266 int64
	_ = v266
	var __phi266 int64
	_ = __phi266
	var v267 int64
	_ = v267
	var __phi267 int64
	_ = __phi267
	var v268 int64
	_ = v268
	var __phi268 int64
	_ = __phi268
	var v269 int32
	_ = v269
	var __phi269 int32
	_ = __phi269
	var v278 int64
	_ = v278
	var v281 int64
	_ = v281
	var v283 int64
	_ = v283
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v314 int64
	_ = v314
	var v315 int64
	_ = v315
	var v329 int32
	_ = v329
	var v334 int64
	_ = v334
	var v335 int64
	_ = v335
	var v337 int64
	_ = v337
	var v339 int64
	_ = v339
	var v342 int64
	_ = v342
	var v344 int64
	_ = v344
	var v346 int64
	_ = v346
	var v348 int64
	_ = v348
	var v371 int64
	_ = v371
	var v409 int64
	_ = v409
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v420 int64
	_ = v420
	var v421 int64
	_ = v421
	var v422 int64
	_ = v422
	var v423 int32
	_ = v423
	var v432 int64
	_ = v432
	var v434 int64
	_ = v434
	var v436 int64
	_ = v436
	var v445 int64
	_ = v445
	var v447 int64
	_ = v447
	var v449 int64
	_ = v449
	var v451 int64
	_ = v451
	var v455 int32
	_ = v455
	var v464 int64
	_ = v464
	var __phi464 int64
	_ = __phi464
	var v465 int64
	_ = v465
	var __phi465 int64
	_ = __phi465
	var v466 int64
	_ = v466
	var __phi466 int64
	_ = __phi466
	var v467 int64
	_ = v467
	var __phi467 int64
	_ = __phi467
	var v468 int64
	_ = v468
	var __phi468 int64
	_ = __phi468
	var v469 int32
	_ = v469
	var __phi469 int32
	_ = __phi469
	var v478 int64
	_ = v478
	var v481 int64
	_ = v481
	var v483 int64
	_ = v483
	var v485 int64
	_ = v485
	var v486 int64
	_ = v486
	var v501 int32
	_ = v501
	var v511 int64
	_ = v511
	var v512 int64
	_ = v512
	var v526 int64
	_ = v526
	var v527 int64
	_ = v527
	var v530 int64
	_ = v530
	var v540 int64
	_ = v540
	var v541 int64
	_ = v541
	var v554 int32
	_ = v554
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v561 int64
	_ = v561
	var v562 int64
	_ = v562
	var v563 int64
	_ = v563
	var v565 int64
	_ = v565
	var v567 int64
	_ = v567
	var v568 int64
	_ = v568
	var v571 int64
	_ = v571
	var v573 int64
	_ = v573
	var v574 int64
	_ = v574
	var v576 int32
	_ = v576
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v585 int64
	_ = v585
	var v586 int64
	_ = v586
	var v598 int64
	_ = v598
	var v599 int64
	_ = v599
	var v601 int64
	_ = v601
	var v603 int64
	_ = v603
	var v606 int64
	_ = v606
	var v608 int64
	_ = v608
	var v610 int64
	_ = v610
	var v612 int64
	_ = v612
	var v633 int64
	_ = v633
	var v636 int64
	_ = v636
	var v671 int64
	_ = v671
	var v675 int64
	_ = v675
	var v684 int64
	_ = v684
	var v685 int64
	_ = v685
	var v686 int64
	_ = v686
	var v687 int64
	_ = v687
	var v688 int64
	_ = v688
	var v689 int32
	_ = v689
	var v698 int64
	_ = v698
	var v700 int64
	_ = v700
	var v702 int64
	_ = v702
	var v711 int64
	_ = v711
	var v713 int64
	_ = v713
	var v715 int64
	_ = v715
	var v717 int64
	_ = v717
	var v721 int32
	_ = v721
	var v730 int64
	_ = v730
	var __phi730 int64
	_ = __phi730
	var v731 int64
	_ = v731
	var __phi731 int64
	_ = __phi731
	var v732 int64
	_ = v732
	var __phi732 int64
	_ = __phi732
	var v733 int64
	_ = v733
	var __phi733 int64
	_ = __phi733
	var v734 int64
	_ = v734
	var __phi734 int64
	_ = __phi734
	var v735 int32
	_ = v735
	var __phi735 int32
	_ = __phi735
	var v744 int64
	_ = v744
	var v747 int64
	_ = v747
	var v749 int64
	_ = v749
	var v751 int64
	_ = v751
	var v752 int64
	_ = v752
	var v767 int32
	_ = v767
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v775 int32
	_ = v775
	var v780 int64
	_ = v780
	var v781 int64
	_ = v781
	var v796 int32
	_ = v796
	var v801 int64
	_ = v801
	var v802 int64
	_ = v802
	var v804 int64
	_ = v804
	var v806 int64
	_ = v806
	var v809 int64
	_ = v809
	var v811 int64
	_ = v811
	var v813 int64
	_ = v813
	var v815 int64
	_ = v815
	var v838 int64
	_ = v838
	var v876 int64
	_ = v876
	var v885 int64
	_ = v885
	var v886 int64
	_ = v886
	var v887 int64
	_ = v887
	var v888 int64
	_ = v888
	var v889 int64
	_ = v889
	var v890 int32
	_ = v890
	var v899 int64
	_ = v899
	var v901 int64
	_ = v901
	var v903 int64
	_ = v903
	var v912 int64
	_ = v912
	var v914 int64
	_ = v914
	var v916 int64
	_ = v916
	var v918 int64
	_ = v918
	var v922 int32
	_ = v922
	var v931 int64
	_ = v931
	var __phi931 int64
	_ = __phi931
	var v932 int64
	_ = v932
	var __phi932 int64
	_ = __phi932
	var v933 int64
	_ = v933
	var __phi933 int64
	_ = __phi933
	var v934 int64
	_ = v934
	var __phi934 int64
	_ = __phi934
	var v935 int64
	_ = v935
	var __phi935 int64
	_ = __phi935
	var v936 int32
	_ = v936
	var __phi936 int32
	_ = __phi936
	var v945 int64
	_ = v945
	var v948 int64
	_ = v948
	var v950 int64
	_ = v950
	var v952 int64
	_ = v952
	var v953 int64
	_ = v953
	var v968 int32
	_ = v968
	var v977 int64
	_ = v977
	var v978 int64
	_ = v978
	var v988 int32
	_ = v988
	var v994 int32
	_ = v994
	var v1000 int64
	_ = v1000
	var v1009 int64
	_ = v1009
	var v1010 int64
	_ = v1010
	var v1011 int64
	_ = v1011
	var v1012 int64
	_ = v1012
	var v1014 int32
	_ = v1014
	var v1019 int64
	_ = v1019
	var v1023 int64
	_ = v1023
	var v1025 int64
	_ = v1025
	var v1027 int64
	_ = v1027
	var v1036 int64
	_ = v1036
	var v1038 int64
	_ = v1038
	var v1040 int64
	_ = v1040
	var v1042 int64
	_ = v1042
	var v1046 int32
	_ = v1046
	var v1055 int64
	_ = v1055
	var __phi1055 int64
	_ = __phi1055
	var v1056 int64
	_ = v1056
	var __phi1056 int64
	_ = __phi1056
	var v1057 int64
	_ = v1057
	var __phi1057 int64
	_ = __phi1057
	var v1058 int64
	_ = v1058
	var __phi1058 int64
	_ = __phi1058
	var v1060 int32
	_ = v1060
	var __phi1060 int32
	_ = __phi1060
	var v1064 int64
	_ = v1064
	var __phi1064 int64
	_ = __phi1064
	var v1069 int64
	_ = v1069
	var v1072 int64
	_ = v1072
	var v1074 int64
	_ = v1074
	var v1076 int64
	_ = v1076
	var v1077 int64
	_ = v1077
	var v1092 int32
	_ = v1092
	var v1093 int64
	_ = v1093
	var v1095 int64
	_ = v1095
	var v1097 int64
	_ = v1097
	var v1100 int64
	_ = v1100
	var v1102 int64
	_ = v1102
	var v1104 int64
	_ = v1104
	var v1106 int64
	_ = v1106
	v8 = int64(0)
	v22 = m.G0
	v24 = v22 - int32(32)
	if l0 == int32(0) {
	} else {
		v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
		v28 = int64(56)
		v30 = int64(65280)
		v32 = int64(40)
		v35 = int64(16711680)
		v37 = int64(24)
		v39 = int64(4278190080)
		v41 = int64(8)
		v62 = v27<<(uint(v28)%64) | v27&v30<<(uint(v32)%64) | (v27&v35<<(uint(v37)%64) | v27&v39<<(uint(v41)%64)) | (int64(base.Ui64(v27)>>(uint(v41)%64))&v39 | int64(base.Ui64(v27)>>(uint(v37)%64))&v35 | (int64(base.Ui64(v27)>>(uint(v32)%64))&v30 | int64(base.Ui64(v27)>>(uint(v28)%64))))
		v63 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v98 = v63<<(uint(v28)%64) | v63&v30<<(uint(v32)%64) | (v63&v35<<(uint(v37)%64) | v63&v39<<(uint(v41)%64)) | (int64(base.Ui64(v63)>>(uint(v41)%64))&v39 | int64(base.Ui64(v63)>>(uint(v37)%64))&v35 | (int64(base.Ui64(v63)>>(uint(v32)%64))&v30 | int64(base.Ui64(v63)>>(uint(v28)%64))))
		if l1 == int32(0) {
			v540 = v8
			v541 = int64(0)
		} else {
			v102 = int64(0)
			if l2 == int32(0) {
				v540 = v8
				v541 = v102
			} else {
				v106 = l2 & int32(15)
				v108 = int32(base.Ui32(l2) >> (uint(int32(4)) % 32))
				if v108 == int32(0) {
					v307 = l1
					v314 = v8
					v315 = v102
				} else {
					v112 = l1
					v119 = v8
					v120 = v102
					v130 = v108
					for {
						v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 8, 8)))
						v133 = int64(56)
						v135 = int64(65280)
						v137 = int64(40)
						v140 = int64(16711680)
						v142 = int64(24)
						v144 = int64(4278190080)
						v146 = int64(8)
						v167 = v132<<(uint(v133)%64) | v132&v135<<(uint(v137)%64) | (v132&v140<<(uint(v142)%64) | v132&v144<<(uint(v146)%64)) | (int64(base.Ui64(v132)>>(uint(v146)%64))&v144 | int64(base.Ui64(v132)>>(uint(v142)%64))&v140 | (int64(base.Ui64(v132)>>(uint(v137)%64))&v135 | int64(base.Ui64(v132)>>(uint(v133)%64))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = v167
						v170 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
						v205 = v170<<(uint(v133)%64) | v170&v135<<(uint(v137)%64) | (v170&v140<<(uint(v142)%64) | v170&v144<<(uint(v146)%64)) | (int64(base.Ui64(v170)>>(uint(v146)%64))&v144 | int64(base.Ui64(v170)>>(uint(v142)%64))&v140 | (int64(base.Ui64(v170)>>(uint(v137)%64))&v135 | int64(base.Ui64(v170)>>(uint(v133)%64))))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v205
						v209 = int64(0)
						v218 = v167 ^ v119
						v219 = v209
						v220 = v209
						v221 = v205 ^ v120
						v222 = v98
						v223 = int32(64)
						for {
							v232 = int64(63)
							v234 = int64(1)
							v236 = v221<<(uint(v232)%64) | int64(base.Ui64(v218)>>(uint(v234)%64))
							v245 = (int64(0)-v218&v234)&int64(-2233785415175766016) ^ int64(base.Ui64(v221)>>(uint(v234)%64))
							v247 = v222 >> (uint(v232) % 64)
							v249 = v218&v247 ^ v219
							v251 = v221&v247 ^ v220
							v255 = v223 - int32(1)
							if v255 != 0 {
								v218 = v236
								v219 = v249
								v220 = v251
								v221 = v245
								v222 = v222 << (uint(v234) % 64)
								v223 = v255
								continue
							} else {
								break
							}
							break
						}
						__phi264 = v236
						__phi265 = v249
						__phi266 = v251
						__phi267 = v245
						__phi268 = v62
						__phi269 = int32(64)
						v264 = __phi264
						v265 = __phi265
						v266 = __phi266
						v267 = __phi267
						v268 = __phi268
						v269 = __phi269
						for {
							v278 = int64(63)
							v281 = v268 >> (uint(v278) % 64)
							v283 = v264&v281 ^ v265
							v285 = v267&v281 ^ v266
							v286 = int64(1)
							v301 = v269 - int32(1)
							if v301 != 0 {
								__phi264 = v267<<(uint(v278)%64) | int64(base.Ui64(v264)>>(uint(v286)%64))
								__phi265 = v283
								__phi266 = v285
								__phi267 = (int64(0)-v264&v286)&int64(-2233785415175766016) ^ int64(base.Ui64(v267)>>(uint(v286)%64))
								__phi268 = v268 << (uint(v286) % 64)
								__phi269 = v301
								v264 = __phi264
								v265 = __phi265
								v266 = __phi266
								v267 = __phi267
								v268 = __phi268
								v269 = __phi269
								continue
							} else {
								break
							}
							break
						}
						v303 = v112 + int32(16)
						v305 = v130 - int32(1)
						if v305 != 0 {
							v112 = v303
							v119 = v283
							v120 = v285
							v130 = v305
							continue
						} else {
							break
						}
						break
					}
					v307 = v303
					v314 = v283
					v315 = v285
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v315
				if v106 != 0 {
					v329 = int32(16) - v106
					if v329 != 0 {
						base.MemoryFill(m, v24|v106, int32(0), v329)
					} else {
					}
					if v106 != 0 {
						base.MemoryCopy(m, v24, v307, v106)
					} else {
					}
					v334 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8)))
					v335 = int64(56)
					v337 = int64(65280)
					v339 = int64(40)
					v342 = int64(16711680)
					v344 = int64(24)
					v346 = int64(4278190080)
					v348 = int64(8)
					v371 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
					v409 = int64(0)
					v418 = v314 ^ (v334<<(uint(v335)%64) | v334&v337<<(uint(v339)%64) | (v334&v342<<(uint(v344)%64) | v334&v346<<(uint(v348)%64)) | (int64(base.Ui64(v334)>>(uint(v348)%64))&v346 | int64(base.Ui64(v334)>>(uint(v344)%64))&v342 | (int64(base.Ui64(v334)>>(uint(v339)%64))&v337 | int64(base.Ui64(v334)>>(uint(v335)%64)))))
					v419 = v409
					v420 = v409
					v421 = v315 ^ (v371<<(uint(v335)%64) | v371&v337<<(uint(v339)%64) | (v371&v342<<(uint(v344)%64) | v371&v346<<(uint(v348)%64)) | (int64(base.Ui64(v371)>>(uint(v348)%64))&v346 | int64(base.Ui64(v371)>>(uint(v344)%64))&v342 | (int64(base.Ui64(v371)>>(uint(v339)%64))&v337 | int64(base.Ui64(v371)>>(uint(v335)%64)))))
					v422 = v98
					v423 = int32(64)
					for {
						v432 = int64(63)
						v434 = int64(1)
						v436 = v421<<(uint(v432)%64) | int64(base.Ui64(v418)>>(uint(v434)%64))
						v445 = (int64(0)-v418&v434)&int64(-2233785415175766016) ^ int64(base.Ui64(v421)>>(uint(v434)%64))
						v447 = v422 >> (uint(v432) % 64)
						v449 = v418&v447 ^ v419
						v451 = v421&v447 ^ v420
						v455 = v423 - int32(1)
						if v455 != 0 {
							v418 = v436
							v419 = v449
							v420 = v451
							v421 = v445
							v422 = v422 << (uint(v434) % 64)
							v423 = v455
							continue
						} else {
							break
						}
						break
					}
					__phi464 = v436
					__phi465 = v449
					__phi466 = v451
					__phi467 = v445
					__phi468 = v62
					__phi469 = int32(64)
					v464 = __phi464
					v465 = __phi465
					v466 = __phi466
					v467 = __phi467
					v468 = __phi468
					v469 = __phi469
					for {
						v478 = int64(63)
						v481 = v468 >> (uint(v478) % 64)
						v483 = v464&v481 ^ v465
						v485 = v467&v481 ^ v466
						v486 = int64(1)
						v501 = v469 - int32(1)
						if v501 != 0 {
							__phi464 = v467<<(uint(v478)%64) | int64(base.Ui64(v464)>>(uint(v486)%64))
							__phi465 = v483
							__phi466 = v485
							__phi467 = (int64(0)-v464&v486)&int64(-2233785415175766016) ^ int64(base.Ui64(v467)>>(uint(v486)%64))
							__phi468 = v468 << (uint(v486) % 64)
							__phi469 = v501
							v464 = __phi464
							v465 = __phi465
							v466 = __phi466
							v467 = __phi467
							v468 = __phi468
							v469 = __phi469
							continue
						} else {
							break
						}
						break
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v485
					v511 = v483
					v512 = v485
				} else {
					v511 = v314
					v512 = v315
				}
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = uint32(v511)
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v512)
				v526 = int64(32)
				v527 = int64(base.Ui64(v511) >> (uint(v526) % 64))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = uint32(v527)
				v530 = int64(base.Ui64(v512) >> (uint(v526) % 64))
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v530)
				v540 = v511
				v541 = v512
			}
		}
		if l4 != 0 {
			v554 = l3
		} else {
			v554 = int32(0)
		}
		if v554 == int32(0) {
			v557 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v977 = v540
			v978 = v541
			v988 = v557
		} else {
			v559 = int32(base.Ui32(l4) >> (uint(int32(4)) % 32))
			v560 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			if v560 != 0 {
				v561 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
				v562 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
				v563 = int64(32)
				v565 = v561 | v562<<(uint(v563)%64)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v565
				v567 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))))
				v568 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))))
				v571 = v567 | v568<<(uint(v563)%64)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = v571
				v573 = v571
				v574 = v565
			} else {
				v573 = v540
				v574 = v541
			}
			v576 = l4 & int32(15)
			if v559 != 0 {
				v578 = v559
				v580 = l3
				v585 = v573
				v586 = v574
				for {
					v598 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 8, 8)))
					v599 = int64(56)
					v601 = int64(65280)
					v603 = int64(40)
					v606 = int64(16711680)
					v608 = int64(24)
					v610 = int64(4278190080)
					v612 = int64(8)
					v633 = v598<<(uint(v599)%64) | v598&v601<<(uint(v603)%64) | (v598&v606<<(uint(v608)%64) | v598&v610<<(uint(v612)%64)) | (int64(base.Ui64(v598)>>(uint(v612)%64))&v610 | int64(base.Ui64(v598)>>(uint(v608)%64))&v606 | (int64(base.Ui64(v598)>>(uint(v603)%64))&v601 | int64(base.Ui64(v598)>>(uint(v599)%64))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8))) = v633
					v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v580)), 0, 8)))
					v671 = v636<<(uint(v599)%64) | v636&v601<<(uint(v603)%64) | (v636&v606<<(uint(v608)%64) | v636&v610<<(uint(v612)%64)) | (int64(base.Ui64(v636)>>(uint(v612)%64))&v610 | int64(base.Ui64(v636)>>(uint(v608)%64))&v606 | (int64(base.Ui64(v636)>>(uint(v603)%64))&v601 | int64(base.Ui64(v636)>>(uint(v599)%64))))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8))) = v671
					v675 = int64(0)
					v684 = v633 ^ v585
					v685 = v675
					v686 = v675
					v687 = v671 ^ v586
					v688 = v98
					v689 = int32(64)
					for {
						v698 = int64(63)
						v700 = int64(1)
						v702 = v687<<(uint(v698)%64) | int64(base.Ui64(v684)>>(uint(v700)%64))
						v711 = (int64(0)-v684&v700)&int64(-2233785415175766016) ^ int64(base.Ui64(v687)>>(uint(v700)%64))
						v713 = v688 >> (uint(v698) % 64)
						v715 = v684&v713 ^ v685
						v717 = v687&v713 ^ v686
						v721 = v689 - int32(1)
						if v721 != 0 {
							v684 = v702
							v685 = v715
							v686 = v717
							v687 = v711
							v688 = v688 << (uint(v700) % 64)
							v689 = v721
							continue
						} else {
							break
						}
						break
					}
					__phi730 = v702
					__phi731 = v715
					__phi732 = v717
					__phi733 = v711
					__phi734 = v62
					__phi735 = int32(64)
					v730 = __phi730
					v731 = __phi731
					v732 = __phi732
					v733 = __phi733
					v734 = __phi734
					v735 = __phi735
					for {
						v744 = int64(63)
						v747 = v734 >> (uint(v744) % 64)
						v749 = v730&v747 ^ v731
						v751 = v733&v747 ^ v732
						v752 = int64(1)
						v767 = v735 - int32(1)
						if v767 != 0 {
							__phi730 = v733<<(uint(v744)%64) | int64(base.Ui64(v730)>>(uint(v752)%64))
							__phi731 = v749
							__phi732 = v751
							__phi733 = (int64(0)-v730&v752)&int64(-2233785415175766016) ^ int64(base.Ui64(v733)>>(uint(v752)%64))
							__phi734 = v734 << (uint(v752) % 64)
							__phi735 = v767
							v730 = __phi730
							v731 = __phi731
							v732 = __phi732
							v733 = __phi733
							v734 = __phi734
							v735 = __phi735
							continue
						} else {
							break
						}
						break
					}
					v769 = v580 + int32(16)
					v771 = v578 - int32(1)
					if v771 != 0 {
						v578 = v771
						v580 = v769
						v585 = v749
						v586 = v751
						continue
					} else {
						break
					}
					break
				}
				v775 = v769
				v780 = v749
				v781 = v751
			} else {
				v775 = l3
				v780 = v573
				v781 = v574
			}
			if v576 == int32(0) {
				v977 = v780
				v978 = v781
				v988 = v560
			} else {
				v796 = int32(16) - v576
				if v796 != 0 {
					base.MemoryFill(m, v576|v24, int32(0), v796)
				} else {
				}
				if v576 != 0 {
					base.MemoryCopy(m, v24, v775, v576)
				} else {
				}
				v801 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 8)))
				v802 = int64(56)
				v804 = int64(65280)
				v806 = int64(40)
				v809 = int64(16711680)
				v811 = int64(24)
				v813 = int64(4278190080)
				v815 = int64(8)
				v838 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 8)))
				v876 = int64(0)
				v885 = v780 ^ (v801<<(uint(v802)%64) | v801&v804<<(uint(v806)%64) | (v801&v809<<(uint(v811)%64) | v801&v813<<(uint(v815)%64)) | (int64(base.Ui64(v801)>>(uint(v815)%64))&v813 | int64(base.Ui64(v801)>>(uint(v811)%64))&v809 | (int64(base.Ui64(v801)>>(uint(v806)%64))&v804 | int64(base.Ui64(v801)>>(uint(v802)%64)))))
				v886 = v876
				v887 = v876
				v888 = v781 ^ (v838<<(uint(v802)%64) | v838&v804<<(uint(v806)%64) | (v838&v809<<(uint(v811)%64) | v838&v813<<(uint(v815)%64)) | (int64(base.Ui64(v838)>>(uint(v815)%64))&v813 | int64(base.Ui64(v838)>>(uint(v811)%64))&v809 | (int64(base.Ui64(v838)>>(uint(v806)%64))&v804 | int64(base.Ui64(v838)>>(uint(v802)%64)))))
				v889 = v98
				v890 = int32(64)
				for {
					v899 = int64(63)
					v901 = int64(1)
					v903 = v888<<(uint(v899)%64) | int64(base.Ui64(v885)>>(uint(v901)%64))
					v912 = (int64(0)-v885&v901)&int64(-2233785415175766016) ^ int64(base.Ui64(v888)>>(uint(v901)%64))
					v914 = v889 >> (uint(v899) % 64)
					v916 = v885&v914 ^ v886
					v918 = v888&v914 ^ v887
					v922 = v890 - int32(1)
					if v922 != 0 {
						v885 = v903
						v886 = v916
						v887 = v918
						v888 = v912
						v889 = v889 << (uint(v901) % 64)
						v890 = v922
						continue
					} else {
						break
					}
					break
				}
				__phi931 = v903
				__phi932 = v916
				__phi933 = v918
				__phi934 = v912
				__phi935 = v62
				__phi936 = int32(64)
				v931 = __phi931
				v932 = __phi932
				v933 = __phi933
				v934 = __phi934
				v935 = __phi935
				v936 = __phi936
				for {
					v945 = int64(63)
					v948 = v935 >> (uint(v945) % 64)
					v950 = v931&v948 ^ v932
					v952 = v934&v948 ^ v933
					v953 = int64(1)
					v968 = v936 - int32(1)
					if v968 != 0 {
						__phi931 = v934<<(uint(v945)%64) | int64(base.Ui64(v931)>>(uint(v953)%64))
						__phi932 = v950
						__phi933 = v952
						__phi934 = (int64(0)-v931&v953)&int64(-2233785415175766016) ^ int64(base.Ui64(v934)>>(uint(v953)%64))
						__phi935 = v935 << (uint(v953) % 64)
						__phi936 = v968
						v931 = __phi931
						v932 = __phi932
						v933 = __phi933
						v934 = __phi934
						v935 = __phi935
						v936 = __phi936
						continue
					} else {
						break
					}
					break
				}
				v977 = v950
				v978 = v952
				v988 = v560
			}
		}
		if v988 != 0 {
			v994 = v988
		} else {
			v994 = l2
		}
		v1000 = int64(0)
		v1009 = v1000
		v1010 = v977 ^ base.I64_extend_i32_u(l4)<<(uint(int64(3))%64)
		v1011 = base.I64_extend_i32_u(v994)<<(uint(int64(3))%64) ^ v978
		v1012 = v1000
		v1014 = int32(64)
		v1019 = v98
		for {
			v1023 = int64(63)
			v1025 = int64(1)
			v1027 = v1011<<(uint(v1023)%64) | int64(base.Ui64(v1010)>>(uint(v1025)%64))
			v1036 = (int64(0)-v1010&v1025)&int64(-2233785415175766016) ^ int64(base.Ui64(v1011)>>(uint(v1025)%64))
			v1038 = v1019 >> (uint(v1023) % 64)
			v1040 = v1010&v1038 ^ v1012
			v1042 = v1011&v1038 ^ v1009
			v1046 = v1014 - int32(1)
			if v1046 != 0 {
				v1009 = v1042
				v1010 = v1027
				v1011 = v1036
				v1012 = v1040
				v1014 = v1046
				v1019 = v1019 << (uint(v1025) % 64)
				continue
			} else {
				break
			}
			break
		}
		__phi1055 = v1042
		__phi1056 = v1027
		__phi1057 = v1036
		__phi1058 = v1040
		__phi1060 = int32(64)
		__phi1064 = v62
		v1055 = __phi1055
		v1056 = __phi1056
		v1057 = __phi1057
		v1058 = __phi1058
		v1060 = __phi1060
		v1064 = __phi1064
		for {
			v1069 = int64(63)
			v1072 = v1064 >> (uint(v1069) % 64)
			v1074 = v1056&v1072 ^ v1058
			v1076 = v1057&v1072 ^ v1055
			v1077 = int64(1)
			v1092 = v1060 - int32(1)
			if v1092 != 0 {
				__phi1055 = v1076
				__phi1056 = v1057<<(uint(v1069)%64) | int64(base.Ui64(v1056)>>(uint(v1077)%64))
				__phi1057 = (int64(0)-v1056&v1077)&int64(-2233785415175766016) ^ int64(base.Ui64(v1057)>>(uint(v1077)%64))
				__phi1058 = v1074
				__phi1060 = v1092
				__phi1064 = v1064 << (uint(v1077) % 64)
				v1055 = __phi1055
				v1056 = __phi1056
				v1057 = __phi1057
				v1058 = __phi1058
				v1060 = __phi1060
				v1064 = __phi1064
				continue
			} else {
				break
			}
			break
		}
		v1093 = int64(56)
		v1095 = int64(65280)
		v1097 = int64(40)
		v1100 = int64(16711680)
		v1102 = int64(24)
		v1104 = int64(4278190080)
		v1106 = int64(8)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 8))) = v1074<<(uint(v1093)%64) | v1074&v1095<<(uint(v1097)%64) | (v1074&v1100<<(uint(v1102)%64) | v1074&v1104<<(uint(v1106)%64)) | (int64(base.Ui64(v1074)>>(uint(v1106)%64))&v1104 | int64(base.Ui64(v1074)>>(uint(v1102)%64))&v1100 | (int64(base.Ui64(v1074)>>(uint(v1097)%64))&v1095 | int64(base.Ui64(v1074)>>(uint(v1093)%64))))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 16, 8))) = v1076<<(uint(v1093)%64) | v1076&v1095<<(uint(v1097)%64) | (v1076&v1100<<(uint(v1102)%64) | v1076&v1104<<(uint(v1106)%64)) | (int64(base.Ui64(v1076)>>(uint(v1106)%64))&v1104 | int64(base.Ui64(v1076)>>(uint(v1102)%64))&v1100 | (int64(base.Ui64(v1076)>>(uint(v1097)%64))&v1095 | int64(base.Ui64(v1076)>>(uint(v1093)%64))))
		if l6 == int32(0) {
		} else {
			base.MemoryCopy(m, l5, v24+int32(16), l6)
		}
	}
	return
}
func F_GetASNInt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v198 int32
	_ = v198
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v221 int32
	_ = v221
	v5 = int32(0)
	v14 = int32(-140)
	if l0 == v5 {
		v221 = v14
		return v221
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = v17 + int32(1)
		if base.Ui32(l3) < base.Ui32(v19) {
			v221 = v14
			return v221
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v17)), 0, 1))))
			if v22 != int32(2) {
				v221 = v14
				return v221
			} else {
				v26 = v17 + int32(2)
				if base.Ui32(l3) < base.Ui32(v26) {
					v221 = v14
					return v221
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 1))))
					v30 = base.I32_extend8_s(v29)
					if int32(0) <= v30 {
						v168 = v29
						v170 = v26
						if base.Ui32(l3) < base.Ui32(v168+v170) {
							v221 = v14
							return v221
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
							if v181 < int32(2) {
								v221 = int32(0)
								return v221
							} else {
								v184 = l0 + v170
								v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
								if v185 != 0 {
									if v185 != int32(255) {
										v221 = int32(0)
										return v221
									} else {
										v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+int32(1))), 0, 1))))
										if int32(0) <= v190 {
											v221 = int32(0)
											return v221
										} else {
											return int32(-146)
										}
									}
								} else {
									v195 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170 + v195
									v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v198 - v195
									if v198 < int32(2) {
										v221 = int32(0)
										return v221
									} else {
										v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
										v206 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v204)), 0, 1))))
										if v206 < int32(0) {
											v221 = int32(0)
											return v221
										} else {
											return int32(-146)
										}
									}
								}
							}
						}
					} else {
						v34 = v29 & int32(127)
						if v30 != int32(-128) {
							if v34 == int32(1) {
								v53 = v17 + int32(3)
								if base.Ui32(l3) < base.Ui32(v53) {
									v221 = v14
									return v221
								} else {
									v55 = int32(128)
									v56 = v53
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v17 + v65 + int32(2)
										v73 = v65
										for {
											v83 = v73 - int32(4)
											if v83 != 0 {
												v73 = v83
												continue
											} else {
												break
											}
											break
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v93 = int32(8)
										v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
										if v58 == int32(0) {
											v139 = v97
										} else {
											v104 = v97
											v106 = v68
											v118 = v104
											v119 = l0 + v106
											v125 = v58
											for {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
												v130 = v127 | v118<<(uint(int32(8))%32)
												v131 = int32(1)
												v134 = v125 - v131
												if v134 != 0 {
													v118 = v130
													v119 = v119 + v131
													v125 = v134
													continue
												} else {
													break
												}
												break
											}
											v139 = v130
										}
									} else {
										v104 = int32(0)
										v106 = v26
										v118 = v104
										v119 = l0 + v106
										v125 = v58
										for {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
											v130 = v127 | v118<<(uint(int32(8))%32)
											v131 = int32(1)
											v134 = v125 - v131
											if v134 != 0 {
												v118 = v130
												v119 = v119 + v131
												v125 = v134
												continue
											} else {
												break
											}
											break
										}
										v139 = v130
									}
									v152 = v139
									v154 = v56
									v158 = v55
									if v152 < int32(0) {
										v221 = v14
										return v221
									} else {
										if base.Ui32(v152) < base.Ui32(v158) {
											v221 = v14
											return v221
										} else {
											v168 = v152
											v170 = v154
											if base.Ui32(l3) < base.Ui32(v168+v170) {
												v221 = v14
												return v221
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
												v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												if v181 < int32(2) {
													v221 = int32(0)
													return v221
												} else {
													v184 = l0 + v170
													v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
													if v185 != 0 {
														if v185 != int32(255) {
															v221 = int32(0)
															return v221
														} else {
															v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+int32(1))), 0, 1))))
															if int32(0) <= v190 {
																v221 = int32(0)
																return v221
															} else {
																return int32(-146)
															}
														}
													} else {
														v195 = int32(1)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170 + v195
														v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v198 - v195
														if v198 < int32(2) {
															v221 = int32(0)
															return v221
														} else {
															v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
															v206 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v204)), 0, 1))))
															if v206 < int32(0) {
																v221 = int32(0)
																return v221
															} else {
																return int32(-146)
															}
														}
													}
												}
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v34) {
									v221 = v14
									return v221
								} else {
									v47 = int32(1) << (uint(v34<<(uint(int32(3))%32)-int32(8)) % 32)
									v48 = v26 + v34
									if base.Ui32(l3) < base.Ui32(v48) {
										v221 = v14
										return v221
									} else {
										if v34 != 0 {
											v55 = v47
											v56 = v48
											v57 = int32(3)
											v58 = v29 & v57
											if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
												v65 = v29 & int32(124)
												v68 = v17 + v65 + int32(2)
												v73 = v65
												for {
													v83 = v73 - int32(4)
													if v83 != 0 {
														v73 = v83
														continue
													} else {
														break
													}
													break
												}
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
												v93 = int32(8)
												v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
												if v58 == int32(0) {
													v139 = v97
												} else {
													v104 = v97
													v106 = v68
													v118 = v104
													v119 = l0 + v106
													v125 = v58
													for {
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
														v130 = v127 | v118<<(uint(int32(8))%32)
														v131 = int32(1)
														v134 = v125 - v131
														if v134 != 0 {
															v118 = v130
															v119 = v119 + v131
															v125 = v134
															continue
														} else {
															break
														}
														break
													}
													v139 = v130
												}
											} else {
												v104 = int32(0)
												v106 = v26
												v118 = v104
												v119 = l0 + v106
												v125 = v58
												for {
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
													v130 = v127 | v118<<(uint(int32(8))%32)
													v131 = int32(1)
													v134 = v125 - v131
													if v134 != 0 {
														v118 = v130
														v119 = v119 + v131
														v125 = v134
														continue
													} else {
														break
													}
													break
												}
												v139 = v130
											}
											v152 = v139
											v154 = v56
											v158 = v55
										} else {
											v152 = int32(0)
											v154 = v26
											v158 = v47
										}
										if v152 < int32(0) {
											v221 = v14
											return v221
										} else {
											if base.Ui32(v152) < base.Ui32(v158) {
												v221 = v14
												return v221
											} else {
												v168 = v152
												v170 = v154
												if base.Ui32(l3) < base.Ui32(v168+v170) {
													v221 = v14
													return v221
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
													v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													if v181 < int32(2) {
														v221 = int32(0)
														return v221
													} else {
														v184 = l0 + v170
														v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
														if v185 != 0 {
															if v185 != int32(255) {
																v221 = int32(0)
																return v221
															} else {
																v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+int32(1))), 0, 1))))
																if int32(0) <= v190 {
																	v221 = int32(0)
																	return v221
																} else {
																	return int32(-146)
																}
															}
														} else {
															v195 = int32(1)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170 + v195
															v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v198 - v195
															if v198 < int32(2) {
																v221 = int32(0)
																return v221
															} else {
																v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
																v206 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v204)), 0, 1))))
																if v206 < int32(0) {
																	v221 = int32(0)
																	return v221
																} else {
																	return int32(-146)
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
						} else {
							v47 = v5
							v48 = v26 + v34
							if base.Ui32(l3) < base.Ui32(v48) {
								v221 = v14
								return v221
							} else {
								if v34 != 0 {
									v55 = v47
									v56 = v48
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v17 + v65 + int32(2)
										v73 = v65
										for {
											v83 = v73 - int32(4)
											if v83 != 0 {
												v73 = v83
												continue
											} else {
												break
											}
											break
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v93 = int32(8)
										v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
										if v58 == int32(0) {
											v139 = v97
										} else {
											v104 = v97
											v106 = v68
											v118 = v104
											v119 = l0 + v106
											v125 = v58
											for {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
												v130 = v127 | v118<<(uint(int32(8))%32)
												v131 = int32(1)
												v134 = v125 - v131
												if v134 != 0 {
													v118 = v130
													v119 = v119 + v131
													v125 = v134
													continue
												} else {
													break
												}
												break
											}
											v139 = v130
										}
									} else {
										v104 = int32(0)
										v106 = v26
										v118 = v104
										v119 = l0 + v106
										v125 = v58
										for {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
											v130 = v127 | v118<<(uint(int32(8))%32)
											v131 = int32(1)
											v134 = v125 - v131
											if v134 != 0 {
												v118 = v130
												v119 = v119 + v131
												v125 = v134
												continue
											} else {
												break
											}
											break
										}
										v139 = v130
									}
									v152 = v139
									v154 = v56
									v158 = v55
								} else {
									v152 = int32(0)
									v154 = v26
									v158 = v47
								}
								if v152 < int32(0) {
									v221 = v14
									return v221
								} else {
									if base.Ui32(v152) < base.Ui32(v158) {
										v221 = v14
										return v221
									} else {
										v168 = v152
										v170 = v154
										if base.Ui32(l3) < base.Ui32(v168+v170) {
											v221 = v14
											return v221
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
											v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
											if v181 < int32(2) {
												v221 = int32(0)
												return v221
											} else {
												v184 = l0 + v170
												v185 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 1))))
												if v185 != 0 {
													if v185 != int32(255) {
														v221 = int32(0)
														return v221
													} else {
														v190 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184+int32(1))), 0, 1))))
														if int32(0) <= v190 {
															v221 = int32(0)
															return v221
														} else {
															return int32(-146)
														}
													}
												} else {
													v195 = int32(1)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170 + v195
													v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v198 - v195
													if v198 < int32(2) {
														v221 = int32(0)
														return v221
													} else {
														v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
														v206 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v204)), 0, 1))))
														if v206 < int32(0) {
															v221 = int32(0)
															return v221
														} else {
															return int32(-146)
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
func F_GetLength_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v134 int32
	_ = v134
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v189 int32
	_ = v189
	v6 = int32(0)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v6
	v17 = int32(-132)
	v19 = v14 + int32(1)
	if base.Ui32(l3) < base.Ui32(v19) {
		v189 = v17
		return v189
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v14)), 0, 1))))
		v23 = base.I32_extend8_s(v22)
		if int32(0) <= v23 {
			v164 = v22
			v167 = v19
			if l4 != 0 {
				if base.Ui32(l3) < base.Ui32(v164+v167) {
					v189 = int32(-132)
					return v189
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
					if v164 == int32(0) {
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
						v189 = v164
						return v189
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
				if v164 == int32(0) {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
					v189 = v164
					return v189
				}
			}
		} else {
			v27 = v22 & int32(127)
			if v23 != int32(-128) {
				if v27 == int32(1) {
					v47 = v19 + v27
					if base.Ui32(l3) < base.Ui32(v47) {
						v189 = v17
						return v189
					} else {
						v49 = int32(128)
						v50 = v47
						v51 = int32(3)
						v52 = v22 & v51
						if base.Ui32(v51) <= base.Ui32(v27-int32(1)) {
							v59 = v22 & int32(124)
							v62 = v14 + v59 + int32(1)
							v68 = v59
							for {
								v77 = v68 - int32(4)
								if v77 != 0 {
									v68 = v77
									continue
								} else {
									break
								}
								break
							}
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62-int32(4))), 0, 4)))
							v87 = int32(8)
							v91 = int32(base.Ui32((v81^base.I32_rotr(v81, int32(16)))&int32(-16711936))>>(uint(v87)%32)) ^ base.I32_rotr(v81, v87)
							if v52 == int32(0) {
								v134 = v91
							} else {
								v99 = v91
								v102 = v62
								v113 = v99
								v114 = l0 + v102
								v115 = v52
								for {
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
									v124 = v121 | v113<<(uint(int32(8))%32)
									v125 = int32(1)
									v128 = v115 - v125
									if v128 != 0 {
										v113 = v124
										v114 = v114 + v125
										v115 = v128
										continue
									} else {
										break
									}
									break
								}
								v134 = v124
							}
						} else {
							v99 = int32(0)
							v102 = v19
							v113 = v99
							v114 = l0 + v102
							v115 = v52
							for {
								v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
								v124 = v121 | v113<<(uint(int32(8))%32)
								v125 = int32(1)
								v128 = v115 - v125
								if v128 != 0 {
									v113 = v124
									v114 = v114 + v125
									v115 = v128
									continue
								} else {
									break
								}
								break
							}
							v134 = v124
						}
						v147 = v134
						v150 = v50
						v153 = v49
						v155 = int32(-140)
						if v147 < int32(0) {
							v189 = v155
							return v189
						} else {
							if base.Ui32(v147) < base.Ui32(v153) {
								v189 = v155
								return v189
							} else {
								v164 = v147
								v167 = v150
								if l4 != 0 {
									if base.Ui32(l3) < base.Ui32(v164+v167) {
										v189 = int32(-132)
										return v189
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
										if v164 == int32(0) {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
											v189 = v164
											return v189
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
									if v164 == int32(0) {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
										v189 = v164
										return v189
									}
								}
							}
						}
					}
				} else {
					if base.Ui32(int32(4)) < base.Ui32(v27) {
						return int32(-140)
					} else {
						v42 = int32(1) << (uint(v27<<(uint(int32(3))%32)-int32(8)) % 32)
						v43 = v19 + v27
						if base.Ui32(l3) < base.Ui32(v43) {
							v189 = v17
							return v189
						} else {
							if v27 != 0 {
								v49 = v42
								v50 = v43
								v51 = int32(3)
								v52 = v22 & v51
								if base.Ui32(v51) <= base.Ui32(v27-int32(1)) {
									v59 = v22 & int32(124)
									v62 = v14 + v59 + int32(1)
									v68 = v59
									for {
										v77 = v68 - int32(4)
										if v77 != 0 {
											v68 = v77
											continue
										} else {
											break
										}
										break
									}
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62-int32(4))), 0, 4)))
									v87 = int32(8)
									v91 = int32(base.Ui32((v81^base.I32_rotr(v81, int32(16)))&int32(-16711936))>>(uint(v87)%32)) ^ base.I32_rotr(v81, v87)
									if v52 == int32(0) {
										v134 = v91
									} else {
										v99 = v91
										v102 = v62
										v113 = v99
										v114 = l0 + v102
										v115 = v52
										for {
											v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v124 = v121 | v113<<(uint(int32(8))%32)
											v125 = int32(1)
											v128 = v115 - v125
											if v128 != 0 {
												v113 = v124
												v114 = v114 + v125
												v115 = v128
												continue
											} else {
												break
											}
											break
										}
										v134 = v124
									}
								} else {
									v99 = int32(0)
									v102 = v19
									v113 = v99
									v114 = l0 + v102
									v115 = v52
									for {
										v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
										v124 = v121 | v113<<(uint(int32(8))%32)
										v125 = int32(1)
										v128 = v115 - v125
										if v128 != 0 {
											v113 = v124
											v114 = v114 + v125
											v115 = v128
											continue
										} else {
											break
										}
										break
									}
									v134 = v124
								}
								v147 = v134
								v150 = v50
								v153 = v49
							} else {
								v147 = int32(0)
								v150 = v19
								v153 = v42
							}
							v155 = int32(-140)
							if v147 < int32(0) {
								v189 = v155
								return v189
							} else {
								if base.Ui32(v147) < base.Ui32(v153) {
									v189 = v155
									return v189
								} else {
									v164 = v147
									v167 = v150
									if l4 != 0 {
										if base.Ui32(l3) < base.Ui32(v164+v167) {
											v189 = int32(-132)
											return v189
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
											if v164 == int32(0) {
												return int32(0)
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
												v189 = v164
												return v189
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
										if v164 == int32(0) {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
											v189 = v164
											return v189
										}
									}
								}
							}
						}
					}
				}
			} else {
				v42 = v6
				v43 = v19 + v27
				if base.Ui32(l3) < base.Ui32(v43) {
					v189 = v17
					return v189
				} else {
					if v27 != 0 {
						v49 = v42
						v50 = v43
						v51 = int32(3)
						v52 = v22 & v51
						if base.Ui32(v51) <= base.Ui32(v27-int32(1)) {
							v59 = v22 & int32(124)
							v62 = v14 + v59 + int32(1)
							v68 = v59
							for {
								v77 = v68 - int32(4)
								if v77 != 0 {
									v68 = v77
									continue
								} else {
									break
								}
								break
							}
							v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v62-int32(4))), 0, 4)))
							v87 = int32(8)
							v91 = int32(base.Ui32((v81^base.I32_rotr(v81, int32(16)))&int32(-16711936))>>(uint(v87)%32)) ^ base.I32_rotr(v81, v87)
							if v52 == int32(0) {
								v134 = v91
							} else {
								v99 = v91
								v102 = v62
								v113 = v99
								v114 = l0 + v102
								v115 = v52
								for {
									v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
									v124 = v121 | v113<<(uint(int32(8))%32)
									v125 = int32(1)
									v128 = v115 - v125
									if v128 != 0 {
										v113 = v124
										v114 = v114 + v125
										v115 = v128
										continue
									} else {
										break
									}
									break
								}
								v134 = v124
							}
						} else {
							v99 = int32(0)
							v102 = v19
							v113 = v99
							v114 = l0 + v102
							v115 = v52
							for {
								v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
								v124 = v121 | v113<<(uint(int32(8))%32)
								v125 = int32(1)
								v128 = v115 - v125
								if v128 != 0 {
									v113 = v124
									v114 = v114 + v125
									v115 = v128
									continue
								} else {
									break
								}
								break
							}
							v134 = v124
						}
						v147 = v134
						v150 = v50
						v153 = v49
					} else {
						v147 = int32(0)
						v150 = v19
						v153 = v42
					}
					v155 = int32(-140)
					if v147 < int32(0) {
						v189 = v155
						return v189
					} else {
						if base.Ui32(v147) < base.Ui32(v153) {
							v189 = v155
							return v189
						} else {
							v164 = v147
							v167 = v150
							if l4 != 0 {
								if base.Ui32(l3) < base.Ui32(v164+v167) {
									v189 = int32(-132)
									return v189
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
									if v164 == int32(0) {
										return int32(0)
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
										v189 = v164
										return v189
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v167
								if v164 == int32(0) {
									return int32(0)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v164
									v189 = v164
									return v189
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_GetOneCertName(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v46 int32
	_ = v46
	if int32(12) < l1 {
		v46 = int32(0)
		return v46
	} else {
		v5 = int32(3)
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1*v5+int32(15939952))), 2, 1))))
		switch v9 - v5 {
		case 0:
			return l0 + int32(455)
		case 1:
			return l0 + int32(260)
		case 2:
			return l0 + int32(520)
		case 3:
			v46 = l0
			return v46
		case 4:
			return l0 + int32(195)
		case 5:
			return l0 + int32(65)
		case 6:
			return l0 + int32(130)
		case 7:
			return l0 + int32(325)
		case 8:
			return l0 + int32(390)
		case 9, 10, 11, 12, 13:
			v46 = int32(0)
			return v46
		case 14:
			return l0 + int32(650)
		case 15:
			return l0 + int32(585)
		default:
			if v9 == int32(152) {
				return l0 + int32(715)
			} else {
				v46 = int32(0)
				return v46
			}
		}
	}
}
func F_GetSafeContent(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30, v30__h uint64
	_, _ = v30, v30__h
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v64 int32
	_ = v64
	var v73 int32
	_ = v73
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v135 int32
	_ = v135
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v171 int32
	_ = v171
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v188 int32
	_ = v188
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v201 int32
	_ = v201
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v223 int32
	_ = v223
	var v224 int32
	_ = v224
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v285 int32
	_ = v285
	var v294 int32
	_ = v294
	var v298 int32
	_ = v298
	var v304 int32
	_ = v304
	var v308 int32
	_ = v308
	var v315 int32
	_ = v315
	var v318 int32
	_ = v318
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v336 int32
	_ = v336
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v360 int32
	_ = v360
	var v363 int32
	_ = v363
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v376 int32
	_ = v376
	var v379 int32
	_ = v379
	var v398 int32
	_ = v398
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v441 int32
	_ = v441
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v464 int32
	_ = v464
	var v466 int32
	_ = v466
	var v469 int32
	_ = v469
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v482 int32
	_ = v482
	var v487 int32
	_ = v487
	var v491 int32
	_ = v491
	var v495 int32
	_ = v495
	var v497 int32
	_ = v497
	var v498 int32
	_ = v498
	var v506 int32
	_ = v506
	var v509 int32
	_ = v509
	var v511 int32
	_ = v511
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v519 int32
	_ = v519
	var v533 int32
	_ = v533
	var v534 int32
	_ = v534
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v543 int32
	_ = v543
	var v544 int32
	_ = v544
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v559 int32
	_ = v559
	var v568 int32
	_ = v568
	var v572 int32
	_ = v572
	var v578 int32
	_ = v578
	var v582 int32
	_ = v582
	var v589 int32
	_ = v589
	var v592 int32
	_ = v592
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v617 int32
	_ = v617
	var v622 int32
	_ = v622
	var v634 int32
	_ = v634
	var v637 int32
	_ = v637
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v650 int32
	_ = v650
	var v653 int32
	_ = v653
	var v672 int32
	_ = v672
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v695 int32
	_ = v695
	var v696 int32
	_ = v696
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v704 int32
	_ = v704
	var v706 int32
	_ = v706
	var v708 int32
	_ = v708
	var v710 int32
	_ = v710
	var v712 int32
	_ = v712
	var v724 int32
	_ = v724
	var v727 int32
	_ = v727
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v736 int32
	_ = v736
	var v739 int32
	_ = v739
	var v740 int32
	_ = v740
	var v744 int32
	_ = v744
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v763 int32
	_ = v763
	var v765 int32
	_ = v765
	var v766 int32
	_ = v766
	var v767 int32
	_ = v767
	var v768 int32
	_ = v768
	var v775 int32
	_ = v775
	var v778 int32
	_ = v778
	var v783 int32
	_ = v783
	var v793 int32
	_ = v793
	var v797 int32
	_ = v797
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v814 int32
	_ = v814
	var v816 int32
	_ = v816
	var v824 int32
	_ = v824
	var v828 int32
	_ = v828
	var v834 int32
	_ = v834
	var v837 int32
	_ = v837
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v844 int32
	_ = v844
	var v849 int32
	_ = v849
	var v862 int32
	_ = v862
	var v864 int32
	_ = v864
	var v867 int32
	_ = v867
	var v878 int32
	_ = v878
	var v880 int32
	_ = v880
	var v902 int32
	_ = v902
	var v906 int32
	_ = v906
	var v907 int32
	_ = v907
	var v908 int32
	_ = v908
	var v922 int32
	_ = v922
	var v925 int32
	_ = v925
	var v928 int32
	_ = v928
	var v938 int32
	_ = v938
	var v941 int32
	_ = v941
	var v943 int32
	_ = v943
	var v946 int32
	_ = v946
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v954 int32
	_ = v954
	var v958 int32
	_ = v958
	var v971 int32
	_ = v971
	var v972 int32
	_ = v972
	var v977 int32
	_ = v977
	var v979 int32
	_ = v979
	var v980 int32
	_ = v980
	var v981 int32
	_ = v981
	var v982 int32
	_ = v982
	var v989 int32
	_ = v989
	var v992 int32
	_ = v992
	var v997 int32
	_ = v997
	var v1007 int32
	_ = v1007
	var v1011 int32
	_ = v1011
	var v1017 int32
	_ = v1017
	var v1021 int32
	_ = v1021
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1038 int32
	_ = v1038
	var v1042 int32
	_ = v1042
	var v1048 int32
	_ = v1048
	var v1051 int32
	_ = v1051
	var v1054 int32
	_ = v1054
	var v1055 int32
	_ = v1055
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1076 int32
	_ = v1076
	var v1078 int32
	_ = v1078
	var v1081 int32
	_ = v1081
	var v1092 int32
	_ = v1092
	var v1094 int32
	_ = v1094
	var v1116 int32
	_ = v1116
	var v1120 int32
	_ = v1120
	var v1126 int32
	_ = v1126
	var v1136 int32
	_ = v1136
	var v1137 int32
	_ = v1137
	var v1140 int32
	_ = v1140
	var v1141 int32
	_ = v1141
	var v1142 int32
	_ = v1142
	var v1156 int32
	_ = v1156
	var v1158 int32
	_ = v1158
	var v1160 int32
	_ = v1160
	var v1161 int32
	_ = v1161
	var v1162 int32
	_ = v1162
	var v1164 int32
	_ = v1164
	var v1173 int32
	_ = v1173
	var v1180 int32
	_ = v1180
	var v1181 int32
	_ = v1181
	var v1184 int32
	_ = v1184
	var v1185 int32
	_ = v1185
	var v1186 int32
	_ = v1186
	var v1200 int32
	_ = v1200
	var v1204 int32
	_ = v1204
	var v1205 int32
	_ = v1205
	var v1211 int32
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1215 int32
	_ = v1215
	var v1221, v1221__h uint64
	_, _ = v1221, v1221__h
	var v1228 int32
	_ = v1228
	var v1231 int32
	_ = v1231
	var v1238 int32
	_ = v1238
	var v1244 int32
	_ = v1244
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1259 int32
	_ = v1259
	var v1260 int32
	_ = v1260
	var v1274 int32
	_ = v1274
	var v1276 int32
	_ = v1276
	var v1278 int32
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1283 int32
	_ = v1283
	var v1292 int32
	_ = v1292
	var v1299 int32
	_ = v1299
	var v1300 int32
	_ = v1300
	var v1303 int32
	_ = v1303
	var v1304 int32
	_ = v1304
	var v1305 int32
	_ = v1305
	var v1319 int32
	_ = v1319
	var v1323 int32
	_ = v1323
	var v1325 int32
	_ = v1325
	var v1326 int32
	_ = v1326
	var v1329 int32
	_ = v1329
	var v1330 int32
	_ = v1330
	var v1331 int32
	_ = v1331
	var v1336 int32
	_ = v1336
	var v1338 int32
	_ = v1338
	var v1339 int32
	_ = v1339
	var v1341 int32
	_ = v1341
	var v1344 int32
	_ = v1344
	var v1348 int32
	_ = v1348
	var v1354 int32
	_ = v1354
	var v1357 int32
	_ = v1357
	var v1362 int32
	_ = v1362
	var v1377 int32
	_ = v1377
	var v1382 int32
	_ = v1382
	var v1396 int32
	_ = v1396
	var v1402 int32
	_ = v1402
	v12 = m.G0
	v14 = v12 - int32(32)
	m.G0 = v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v16
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(0)
	v22 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v14 + int32(32)
	return v1402
L2:
	;
	return int32(0)
L3:
	;
	if v22 == int32(0) {
		v1402 = int32(-125)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v28 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v28
	v30, v30__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v22, v28, v30, v30__h)
	v39 = m.G0
	v41 = v39 - int32(32)
	m.G0 = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = v28
	base.Simd_p_v128_store(m, v41, v28, v30, v30__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = int32(21)
	v54 = F_GetASN_Items(m, int32(15938354), v41, int32(1), v28, l1, v14+int32(24), l3)
	mBase = m.M
	if v54 == v28 {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	F_wolfSSL_Free(m, v22)
	mBase = m.M
	v1396 = m.ExcPending
	if v1396 != 0 {
		goto L2
	} else {
		goto L296
	}
L6:
	;
	if v54 < int32(0) {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(28))), 0, 4))) = v57
	goto L9
L8:
	;
	goto L9
L9:
	;
	m.G0 = v41 + int32(32)
	goto L6
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v64 {
		goto L13
	} else {
		goto L14
	}
L11:
	;
	goto L12
L12:
	;
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = v105
	v108 = v14 + int32(24)
	v110 = v14 + int32(19)
	v113 = int32(-173)
	if l1 == int32(0) {
		v131 = v113
		goto L23
	} else {
		goto L24
	}
L13:
	;
	v73 = v64 + int32(1)
	goto L16
L14:
	;
	goto L15
L15:
	;
	v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v100 == int32(0) {
		goto L5
	} else {
		goto L20
	}
L16:
	;
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v81
	F_wolfSSL_Free(m, v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L2
	} else {
		goto L18
	}
L17:
	;
	goto L15
L18:
	;
	v85 = int32(1)
	v86 = v73 - v85
	if base.Ui32(v85) < base.Ui32(v86) {
		v73 = v86
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	F_wolfSSL_Free(m, v100)
	mBase = m.M
	v104 = m.ExcPending
	if v104 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	goto L5
L22:
	;
	if v131 < int32(0) {
		goto L28
	} else {
		goto L29
	}
L23:
	;
	goto L22
L24:
	;
	if v108 == int32(0) {
		v131 = v113
		goto L23
	} else {
		goto L25
	}
L25:
	;
	if v110 == int32(0) {
		v131 = v113
		goto L23
	} else {
		goto L26
	}
L26:
	;
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4)))
	v123 = v121 + int32(1)
	if base.Ui32(l3) < base.Ui32(v123) {
		v131 = int32(-132)
		goto L23
	} else {
		goto L27
	}
L27:
	;
	v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v121)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v110)), 0, 1))) = uint8(v126)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 0, 4))) = v123
	v131 = int32(0)
	goto L23
L28:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v135 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	goto L30
L30:
	;
	v176 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 19, 1))))
	if v176 != int32(160) {
		goto L40
	} else {
		goto L41
	}
L31:
	;
	v144 = v135 + int32(1)
	goto L34
L32:
	;
	goto L33
L33:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v171 == int32(0) {
		goto L5
	} else {
		goto L38
	}
L34:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v152
	F_wolfSSL_Free(m, v151)
	mBase = m.M
	v155 = m.ExcPending
	if v155 != 0 {
		goto L2
	} else {
		goto L36
	}
L35:
	;
	goto L33
L36:
	;
	v156 = int32(1)
	v157 = v144 - v156
	if base.Ui32(v156) < base.Ui32(v157) {
		v144 = v157
		goto L34
	} else {
		goto L37
	}
L37:
	;
	goto L35
L38:
	;
	F_wolfSSL_Free(m, v171)
	mBase = m.M
	v175 = m.ExcPending
	if v175 != 0 {
		goto L2
	} else {
		goto L39
	}
L39:
	;
	goto L5
L40:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v179 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	v221 = v14 + int32(24)
	v223 = v14 + int32(20)
	v224 = int32(0)
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v224
	v235 = int32(-132)
	v237 = v232 + int32(1)
	if base.Ui32(l3) < base.Ui32(v237) {
		v398 = v235
		goto L53
	} else {
		goto L54
	}
L43:
	;
	v188 = v179 + int32(1)
	goto L46
L44:
	;
	goto L45
L45:
	;
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v215 == int32(0) {
		goto L5
	} else {
		goto L50
	}
L46:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v196
	F_wolfSSL_Free(m, v195)
	mBase = m.M
	v199 = m.ExcPending
	if v199 != 0 {
		goto L2
	} else {
		goto L48
	}
L47:
	;
	goto L45
L48:
	;
	v200 = int32(1)
	v201 = v188 - v200
	if base.Ui32(v200) < base.Ui32(v201) {
		v188 = v201
		goto L46
	} else {
		goto L49
	}
L49:
	;
	goto L47
L50:
	;
	F_wolfSSL_Free(m, v215)
	mBase = m.M
	v219 = m.ExcPending
	if v219 != 0 {
		goto L2
	} else {
		goto L51
	}
L51:
	;
	goto L5
L52:
	;
	if v416 <= int32(0) {
		goto L89
	} else {
		goto L90
	}
L53:
	;
	v416 = v398
	goto L52
L54:
	;
	v240 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v232)), 0, 1))))
	v241 = base.I32_extend8_s(v240)
	if int32(0) <= v241 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	if base.Ui32(l3) < base.Ui32(v376+v379) {
		v398 = int32(-132)
		goto L53
	} else {
		goto L85
	}
L56:
	;
	v376 = v240
	v379 = v237
	goto L55
L57:
	;
	goto L58
L58:
	;
	v245 = v240 & int32(127)
	if v241 != int32(-128) {
		goto L62
	} else {
		goto L63
	}
L59:
	;
	v368 = int32(-140)
	if v360 < int32(0) {
		v398 = v368
		goto L53
	} else {
		goto L83
	}
L60:
	;
	v269 = int32(3)
	v270 = v240 & v269
	if base.Ui32(v269) <= base.Ui32(v245-int32(1)) {
		goto L73
	} else {
		goto L74
	}
L61:
	;
	v265 = v232 + int32(2)
	if base.Ui32(l3) < base.Ui32(v265) {
		v398 = v235
		goto L53
	} else {
		goto L71
	}
L62:
	;
	if v245 == int32(1) {
		goto L61
	} else {
		goto L65
	}
L63:
	;
	v259 = v224
	goto L64
L64:
	;
	v260 = v237 + v245
	if base.Ui32(l3) < base.Ui32(v260) {
		v398 = v235
		goto L53
	} else {
		goto L69
	}
L65:
	;
	if base.Ui32(int32(4)) < base.Ui32(v245) {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v416 = int32(-140)
	goto L52
L67:
	;
	goto L68
L68:
	;
	v259 = int32(1) << (uint(v245<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L64
L69:
	;
	if v245 != 0 {
		v267 = v259
		v268 = v260
		goto L60
	} else {
		goto L70
	}
L70:
	;
	v360 = int32(0)
	v363 = v237
	v366 = v259
	goto L59
L71:
	;
	v267 = int32(128)
	v268 = v265
	goto L60
L72:
	;
	v360 = v348
	v363 = v268
	v366 = v267
	goto L59
L73:
	;
	v277 = v240 & int32(124)
	v280 = v232 + v277 + int32(1)
	v285 = v277
	goto L76
L74:
	;
	v315 = int32(0)
	v318 = v237
	goto L75
L75:
	;
	v328 = v315
	v329 = l1 + v318
	v330 = v270
	goto L80
L76:
	;
	v294 = v285 - int32(4)
	if v294 != 0 {
		v285 = v294
		goto L76
	} else {
		goto L78
	}
L77:
	;
	v298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v280-int32(4))), 0, 4)))
	v304 = int32(8)
	v308 = int32(base.Ui32((v298^base.I32_rotr(v298, int32(16)))&int32(-16711936))>>(uint(v304)%32)) ^ base.I32_rotr(v298, v304)
	if v270 == int32(0) {
		v348 = v308
		goto L72
	} else {
		goto L79
	}
L78:
	;
	goto L77
L79:
	;
	v315 = v308
	v318 = v280
	goto L75
L80:
	;
	v336 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 0, 1))))
	v339 = v336 | v328<<(uint(int32(8))%32)
	v340 = int32(1)
	v343 = v330 - v340
	if v343 != 0 {
		v328 = v339
		v329 = v329 + v340
		v330 = v343
		goto L80
	} else {
		goto L82
	}
L81:
	;
	v348 = v339
	goto L72
L82:
	;
	goto L81
L83:
	;
	if base.Ui32(v360) < base.Ui32(v366) {
		v398 = v368
		goto L53
	} else {
		goto L84
	}
L84:
	;
	v376 = v360
	v379 = v363
	goto L55
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 4))) = v379
	if v376 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L86:
	;
	v416 = int32(0)
	goto L52
L87:
	;
	goto L88
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v223)), 0, 4))) = v376
	v398 = v376
	goto L53
L89:
	;
	v419 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v419 {
		goto L92
	} else {
		goto L93
	}
L90:
	;
	goto L91
L91:
	;
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	if v460 == int32(2125886499) {
		goto L102
	} else {
		goto L103
	}
L92:
	;
	v428 = v419 + int32(1)
	goto L95
L93:
	;
	goto L94
L94:
	;
	v455 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v455 == int32(0) {
		goto L5
	} else {
		goto L99
	}
L95:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v436
	F_wolfSSL_Free(m, v435)
	mBase = m.M
	v439 = m.ExcPending
	if v439 != 0 {
		goto L2
	} else {
		goto L97
	}
L96:
	;
	goto L94
L97:
	;
	v440 = int32(1)
	v441 = v428 - v440
	if base.Ui32(v440) < base.Ui32(v441) {
		v428 = v441
		goto L95
	} else {
		goto L98
	}
L98:
	;
	goto L96
L99:
	;
	F_wolfSSL_Free(m, v455)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L2
	} else {
		goto L100
	}
L100:
	;
	goto L5
L101:
	;
	F_freeSafe(m, v22)
	mBase = m.M
	v1382 = m.ExcPending
	if v1382 != 0 {
		goto L2
	} else {
		goto L295
	}
L102:
	;
	v464 = v14 + int32(24)
	v466 = v14 + int32(19)
	v469 = int32(-173)
	if l1 == int32(0) {
		v487 = v469
		goto L106
	} else {
		goto L107
	}
L103:
	;
	goto L104
L104:
	;
	v693 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4))) = v693
	v695 = F_wolfSSL_Malloc(m, v693)
	mBase = m.M
	v696 = m.ExcPending
	if v696 != 0 {
		goto L2
	} else {
		goto L151
	}
L105:
	;
	if v487 < int32(0) {
		goto L101
	} else {
		goto L111
	}
L106:
	;
	goto L105
L107:
	;
	if v464 == int32(0) {
		v487 = v469
		goto L106
	} else {
		goto L108
	}
L108:
	;
	if v466 == int32(0) {
		v487 = v469
		goto L106
	} else {
		goto L109
	}
L109:
	;
	v477 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4)))
	v479 = v477 + int32(1)
	if base.Ui32(l3) < base.Ui32(v479) {
		v487 = int32(-132)
		goto L106
	} else {
		goto L110
	}
L110:
	;
	v482 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v477)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 0, 1))) = uint8(v482)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v464)), 0, 4))) = v479
	v487 = int32(0)
	goto L106
L111:
	;
	v491 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 19, 1))))
	if v491 != int32(4) {
		goto L101
	} else {
		goto L112
	}
L112:
	;
	v495 = v14 + int32(24)
	v497 = v14 + int32(20)
	v498 = int32(0)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v498
	v509 = int32(-132)
	v511 = v506 + int32(1)
	if base.Ui32(l3) < base.Ui32(v511) {
		v672 = v509
		goto L114
	} else {
		goto L115
	}
L113:
	;
	if v690 <= int32(0) {
		goto L101
	} else {
		goto L150
	}
L114:
	;
	v690 = v672
	goto L113
L115:
	;
	v514 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v506)), 0, 1))))
	v515 = base.I32_extend8_s(v514)
	if int32(0) <= v515 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	if base.Ui32(l3) < base.Ui32(v650+v653) {
		v672 = int32(-132)
		goto L114
	} else {
		goto L146
	}
L117:
	;
	v650 = v514
	v653 = v511
	goto L116
L118:
	;
	goto L119
L119:
	;
	v519 = v514 & int32(127)
	if v515 != int32(-128) {
		goto L123
	} else {
		goto L124
	}
L120:
	;
	v642 = int32(-140)
	if v634 < int32(0) {
		v672 = v642
		goto L114
	} else {
		goto L144
	}
L121:
	;
	v543 = int32(3)
	v544 = v514 & v543
	if base.Ui32(v543) <= base.Ui32(v519-int32(1)) {
		goto L134
	} else {
		goto L135
	}
L122:
	;
	v539 = v506 + int32(2)
	if base.Ui32(l3) < base.Ui32(v539) {
		v672 = v509
		goto L114
	} else {
		goto L132
	}
L123:
	;
	if v519 == int32(1) {
		goto L122
	} else {
		goto L126
	}
L124:
	;
	v533 = v498
	goto L125
L125:
	;
	v534 = v511 + v519
	if base.Ui32(l3) < base.Ui32(v534) {
		v672 = v509
		goto L114
	} else {
		goto L130
	}
L126:
	;
	if base.Ui32(int32(4)) < base.Ui32(v519) {
		goto L127
	} else {
		goto L128
	}
L127:
	;
	v690 = int32(-140)
	goto L113
L128:
	;
	goto L129
L129:
	;
	v533 = int32(1) << (uint(v519<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L125
L130:
	;
	if v519 != 0 {
		v541 = v533
		v542 = v534
		goto L121
	} else {
		goto L131
	}
L131:
	;
	v634 = int32(0)
	v637 = v511
	v640 = v533
	goto L120
L132:
	;
	v541 = int32(128)
	v542 = v539
	goto L121
L133:
	;
	v634 = v622
	v637 = v542
	v640 = v541
	goto L120
L134:
	;
	v551 = v514 & int32(124)
	v554 = v506 + v551 + int32(1)
	v559 = v551
	goto L137
L135:
	;
	v589 = int32(0)
	v592 = v511
	goto L136
L136:
	;
	v602 = v589
	v603 = l1 + v592
	v604 = v544
	goto L141
L137:
	;
	v568 = v559 - int32(4)
	if v568 != 0 {
		v559 = v568
		goto L137
	} else {
		goto L139
	}
L138:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v554-int32(4))), 0, 4)))
	v578 = int32(8)
	v582 = int32(base.Ui32((v572^base.I32_rotr(v572, int32(16)))&int32(-16711936))>>(uint(v578)%32)) ^ base.I32_rotr(v572, v578)
	if v544 == int32(0) {
		v622 = v582
		goto L133
	} else {
		goto L140
	}
L139:
	;
	goto L138
L140:
	;
	v589 = v582
	v592 = v554
	goto L136
L141:
	;
	v610 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 1))))
	v613 = v610 | v602<<(uint(int32(8))%32)
	v614 = int32(1)
	v617 = v604 - v614
	if v617 != 0 {
		v602 = v613
		v603 = v603 + v614
		v604 = v617
		goto L141
	} else {
		goto L143
	}
L142:
	;
	v622 = v613
	goto L133
L143:
	;
	goto L142
L144:
	;
	if base.Ui32(v634) < base.Ui32(v640) {
		v672 = v642
		goto L114
	} else {
		goto L145
	}
L145:
	;
	v650 = v634
	v653 = v637
	goto L116
L146:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495)), 0, 4))) = v653
	if v650 == int32(0) {
		goto L147
	} else {
		goto L148
	}
L147:
	;
	v690 = int32(0)
	goto L113
L148:
	;
	goto L149
L149:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v497)), 0, 4))) = v650
	v672 = v650
	goto L114
L150:
	;
	goto L104
L151:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v695
	if v695 == int32(0) {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	F_freeSafe(m, v22)
	mBase = m.M
	v1377 = m.ExcPending
	if v1377 != 0 {
		goto L2
	} else {
		goto L294
	}
L153:
	;
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	if v700 != 0 {
		goto L154
	} else {
		goto L155
	}
L154:
	;
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	base.MemoryCopy(m, v695, l1+v701, v700)
	goto L156
L155:
	;
	goto L156
L156:
	;
	v704 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v704
	v706 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v706
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v708
	v710 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v712 = v14 + int32(24)
	v724 = int32(-140)
	if v710 == v706 {
		v902 = v724
		goto L158
	} else {
		goto L159
	}
L157:
	;
	if v902 < int32(0) {
		goto L101
	} else {
		goto L192
	}
L158:
	;
	goto L157
L159:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4)))
	v729 = v727 + int32(1)
	if base.Ui32(v708) < base.Ui32(v729) {
		v902 = v724
		goto L158
	} else {
		goto L160
	}
L160:
	;
	v732 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v727)), 0, 1))))
	if v732 != int32(48) {
		v902 = v724
		goto L158
	} else {
		goto L161
	}
L161:
	;
	v736 = v727 + int32(2)
	if base.Ui32(v708) < base.Ui32(v736) {
		v902 = v724
		goto L158
	} else {
		goto L162
	}
L162:
	;
	v739 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v729)), 0, 1))))
	v740 = base.I32_extend8_s(v739)
	if int32(0) <= v740 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	if base.Ui32(v708) < base.Ui32(v878+v880) {
		v902 = v724
		goto L158
	} else {
		goto L191
	}
L164:
	;
	v878 = v739
	v880 = v736
	goto L163
L165:
	;
	goto L166
L166:
	;
	v744 = v739 & int32(127)
	if v740 != int32(-128) {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	if v862 < int32(0) {
		v902 = v724
		goto L158
	} else {
		goto L189
	}
L168:
	;
	v767 = int32(3)
	v768 = v739 & v767
	if base.Ui32(v767) <= base.Ui32(v744-int32(1)) {
		goto L179
	} else {
		goto L180
	}
L169:
	;
	v763 = v727 + int32(3)
	if base.Ui32(v708) < base.Ui32(v763) {
		v902 = v724
		goto L158
	} else {
		goto L177
	}
L170:
	;
	if v744 == int32(1) {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	v757 = v706
	goto L172
L172:
	;
	v758 = v736 + v744
	if base.Ui32(v708) < base.Ui32(v758) {
		v902 = v724
		goto L158
	} else {
		goto L175
	}
L173:
	;
	if base.Ui32(int32(4)) < base.Ui32(v744) {
		v902 = v724
		goto L158
	} else {
		goto L174
	}
L174:
	;
	v757 = int32(1) << (uint(v744<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L172
L175:
	;
	if v744 != 0 {
		v765 = v757
		v766 = v758
		goto L168
	} else {
		goto L176
	}
L176:
	;
	v862 = int32(0)
	v864 = v736
	v867 = v757
	goto L167
L177:
	;
	v765 = int32(128)
	v766 = v763
	goto L168
L178:
	;
	v862 = v849
	v864 = v766
	v867 = v765
	goto L167
L179:
	;
	v775 = v739 & int32(124)
	v778 = v727 + v775 + int32(2)
	v783 = v775
	goto L182
L180:
	;
	v814 = int32(0)
	v816 = v736
	goto L181
L181:
	;
	v824 = v710 + v816
	v828 = v814
	v834 = v768
	goto L186
L182:
	;
	v793 = v783 - int32(4)
	if v793 != 0 {
		v783 = v793
		goto L182
	} else {
		goto L184
	}
L183:
	;
	v797 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v778-int32(4))), 0, 4)))
	v803 = int32(8)
	v807 = int32(base.Ui32((v797^base.I32_rotr(v797, int32(16)))&int32(-16711936))>>(uint(v803)%32)) ^ base.I32_rotr(v797, v803)
	if v768 == int32(0) {
		v849 = v807
		goto L178
	} else {
		goto L185
	}
L184:
	;
	goto L183
L185:
	;
	v814 = v807
	v816 = v778
	goto L181
L186:
	;
	v837 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v824)), 0, 1))))
	v840 = v837 | v828<<(uint(int32(8))%32)
	v841 = int32(1)
	v844 = v834 - v841
	if v844 != 0 {
		v824 = v824 + v841
		v828 = v840
		v834 = v844
		goto L186
	} else {
		goto L188
	}
L187:
	;
	v849 = v840
	goto L178
L188:
	;
	goto L187
L189:
	;
	if base.Ui32(v862) < base.Ui32(v867) {
		v902 = v724
		goto L158
	} else {
		goto L190
	}
L190:
	;
	v878 = v862
	v880 = v864
	goto L163
L191:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(12))), 0, 4))) = v878
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v712)), 0, 4))) = v880
	v902 = v878
	goto L158
L192:
	;
	v906 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v907 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	v908 = v906 + v907
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4))) = v908
	if base.Ui32(v906) < base.Ui32(v908) {
		goto L193
	} else {
		goto L194
	}
L193:
	;
	goto L196
L194:
	;
	v1354 = v902
	v1357 = v906
	goto L195
L195:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v22
	v1362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v1362 + v1357
	v1402 = v1354
	goto L1
L196:
	;
	v922 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4))) = v922
	v925 = v14 + int32(24)
	v928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v938 = int32(-140)
	if v710 == v922 {
		v1116 = v938
		goto L199
	} else {
		goto L200
	}
L197:
	;
	v1354 = v1228
	v1357 = v1339
	goto L195
L198:
	;
	if v1116 < int32(0) {
		goto L233
	} else {
		goto L234
	}
L199:
	;
	goto L198
L200:
	;
	v941 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 0, 4)))
	v943 = v941 + int32(1)
	if base.Ui32(v928) < base.Ui32(v943) {
		v1116 = v938
		goto L199
	} else {
		goto L201
	}
L201:
	;
	v946 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v941)), 0, 1))))
	if v946 != int32(48) {
		v1116 = v938
		goto L199
	} else {
		goto L202
	}
L202:
	;
	v950 = v941 + int32(2)
	if base.Ui32(v928) < base.Ui32(v950) {
		v1116 = v938
		goto L199
	} else {
		goto L203
	}
L203:
	;
	v953 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v943)), 0, 1))))
	v954 = base.I32_extend8_s(v953)
	if int32(0) <= v954 {
		goto L205
	} else {
		goto L206
	}
L204:
	;
	if base.Ui32(v928) < base.Ui32(v1092+v1094) {
		v1116 = v938
		goto L199
	} else {
		goto L232
	}
L205:
	;
	v1092 = v953
	v1094 = v950
	goto L204
L206:
	;
	goto L207
L207:
	;
	v958 = v953 & int32(127)
	if v954 != int32(-128) {
		goto L211
	} else {
		goto L212
	}
L208:
	;
	if v1076 < int32(0) {
		v1116 = v938
		goto L199
	} else {
		goto L230
	}
L209:
	;
	v981 = int32(3)
	v982 = v953 & v981
	if base.Ui32(v981) <= base.Ui32(v958-int32(1)) {
		goto L220
	} else {
		goto L221
	}
L210:
	;
	v977 = v941 + int32(3)
	if base.Ui32(v928) < base.Ui32(v977) {
		v1116 = v938
		goto L199
	} else {
		goto L218
	}
L211:
	;
	if v958 == int32(1) {
		goto L210
	} else {
		goto L214
	}
L212:
	;
	v971 = v922
	goto L213
L213:
	;
	v972 = v950 + v958
	if base.Ui32(v928) < base.Ui32(v972) {
		v1116 = v938
		goto L199
	} else {
		goto L216
	}
L214:
	;
	if base.Ui32(int32(4)) < base.Ui32(v958) {
		v1116 = v938
		goto L199
	} else {
		goto L215
	}
L215:
	;
	v971 = int32(1) << (uint(v958<<(uint(int32(3))%32)-int32(8)) % 32)
	goto L213
L216:
	;
	if v958 != 0 {
		v979 = v971
		v980 = v972
		goto L209
	} else {
		goto L217
	}
L217:
	;
	v1076 = int32(0)
	v1078 = v950
	v1081 = v971
	goto L208
L218:
	;
	v979 = int32(128)
	v980 = v977
	goto L209
L219:
	;
	v1076 = v1063
	v1078 = v980
	v1081 = v979
	goto L208
L220:
	;
	v989 = v953 & int32(124)
	v992 = v941 + v989 + int32(2)
	v997 = v989
	goto L223
L221:
	;
	v1028 = int32(0)
	v1030 = v950
	goto L222
L222:
	;
	v1038 = v710 + v1030
	v1042 = v1028
	v1048 = v982
	goto L227
L223:
	;
	v1007 = v997 - int32(4)
	if v1007 != 0 {
		v997 = v1007
		goto L223
	} else {
		goto L225
	}
L224:
	;
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v710+v992-int32(4))), 0, 4)))
	v1017 = int32(8)
	v1021 = int32(base.Ui32((v1011^base.I32_rotr(v1011, int32(16)))&int32(-16711936))>>(uint(v1017)%32)) ^ base.I32_rotr(v1011, v1017)
	if v982 == int32(0) {
		v1063 = v1021
		goto L219
	} else {
		goto L226
	}
L225:
	;
	goto L224
L226:
	;
	v1028 = v1021
	v1030 = v992
	goto L222
L227:
	;
	v1051 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1038)), 0, 1))))
	v1054 = v1051 | v1042<<(uint(int32(8))%32)
	v1055 = int32(1)
	v1058 = v1048 - v1055
	if v1058 != 0 {
		v1038 = v1038 + v1055
		v1042 = v1054
		v1048 = v1058
		goto L227
	} else {
		goto L229
	}
L228:
	;
	v1063 = v1054
	goto L219
L229:
	;
	goto L228
L230:
	;
	if base.Ui32(v1076) < base.Ui32(v1081) {
		v1116 = v938
		goto L199
	} else {
		goto L231
	}
L231:
	;
	v1092 = v1076
	v1094 = v1078
	goto L204
L232:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(8))), 0, 4))) = v1092
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v925)), 0, 4))) = v1094
	v1116 = v1092
	goto L199
L233:
	;
	v1120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v1120 {
		goto L236
	} else {
		goto L237
	}
L234:
	;
	goto L235
L235:
	;
	v1161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v1162 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v1162 < v1161 {
		goto L248
	} else {
		goto L249
	}
L236:
	;
	v1126 = v1120 + int32(1)
	goto L239
L237:
	;
	goto L238
L238:
	;
	v1156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v1156 != 0 {
		goto L243
	} else {
		goto L244
	}
L239:
	;
	v1136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1136)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v1137
	F_wolfSSL_Free(m, v1136)
	mBase = m.M
	v1140 = m.ExcPending
	if v1140 != 0 {
		goto L2
	} else {
		goto L241
	}
L240:
	;
	goto L238
L241:
	;
	v1141 = int32(1)
	v1142 = v1126 - v1141
	if base.Ui32(v1141) < base.Ui32(v1142) {
		v1126 = v1142
		goto L239
	} else {
		goto L242
	}
L242:
	;
	goto L240
L243:
	;
	F_wolfSSL_Free(m, v1156)
	mBase = m.M
	v1158 = m.ExcPending
	if v1158 != 0 {
		goto L2
	} else {
		goto L246
	}
L244:
	;
	goto L245
L245:
	;
	F_wolfSSL_Free(m, v22)
	mBase = m.M
	v1160 = m.ExcPending
	if v1160 != 0 {
		goto L2
	} else {
		goto L247
	}
L246:
	;
	goto L245
L247:
	;
	v1402 = v1116
	goto L1
L248:
	;
	v1164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v1164 {
		goto L251
	} else {
		goto L252
	}
L249:
	;
	goto L250
L250:
	;
	v1205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
	v1212 = int32(0)
	v1213 = m.G0
	v1215 = v1213 - int32(32)
	m.G0 = v1215
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 24, 4))) = v1212
	v1221, v1221__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v1215, v1212, v1221, v1221__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 16, 4))) = int32(21)
	v1228 = F_GetASN_Items(m, int32(15938354), v1215, int32(1), v1212, v710, v14+int32(24), v1211)
	mBase = m.M
	if v1228 == v1212 {
		goto L261
	} else {
		goto L262
	}
L251:
	;
	v1173 = v1164 + int32(1)
	goto L254
L252:
	;
	goto L253
L253:
	;
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v1200 == int32(0) {
		goto L5
	} else {
		goto L258
	}
L254:
	;
	v1180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v1181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1180)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v1181
	F_wolfSSL_Free(m, v1180)
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L2
	} else {
		goto L256
	}
L255:
	;
	goto L253
L256:
	;
	v1185 = int32(1)
	v1186 = v1173 - v1185
	if base.Ui32(v1185) < base.Ui32(v1186) {
		v1173 = v1186
		goto L254
	} else {
		goto L257
	}
L257:
	;
	goto L255
L258:
	;
	F_wolfSSL_Free(m, v1200)
	mBase = m.M
	v1204 = m.ExcPending
	if v1204 != 0 {
		goto L2
	} else {
		goto L259
	}
L259:
	;
	goto L5
L260:
	;
	if v1228 < int32(0) {
		goto L264
	} else {
		goto L265
	}
L261:
	;
	v1231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1215)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(28))), 0, 4))) = v1231
	goto L263
L262:
	;
	goto L263
L263:
	;
	m.G0 = v1215 + int32(32)
	goto L260
L264:
	;
	v1238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v1238 {
		goto L267
	} else {
		goto L268
	}
L265:
	;
	goto L266
L266:
	;
	v1279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	if base.Ui32(v1280+v1205) < base.Ui32(v1279) {
		goto L279
	} else {
		goto L280
	}
L267:
	;
	v1244 = v1238 + int32(1)
	goto L270
L268:
	;
	goto L269
L269:
	;
	v1274 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v1274 != 0 {
		goto L274
	} else {
		goto L275
	}
L270:
	;
	v1254 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1254)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v1255
	F_wolfSSL_Free(m, v1254)
	mBase = m.M
	v1258 = m.ExcPending
	if v1258 != 0 {
		goto L2
	} else {
		goto L272
	}
L271:
	;
	goto L269
L272:
	;
	v1259 = int32(1)
	v1260 = v1244 - v1259
	if base.Ui32(v1259) < base.Ui32(v1260) {
		v1244 = v1260
		goto L270
	} else {
		goto L273
	}
L273:
	;
	goto L271
L274:
	;
	F_wolfSSL_Free(m, v1274)
	mBase = m.M
	v1276 = m.ExcPending
	if v1276 != 0 {
		goto L2
	} else {
		goto L277
	}
L275:
	;
	goto L276
L276:
	;
	F_wolfSSL_Free(m, v22)
	mBase = m.M
	v1278 = m.ExcPending
	if v1278 != 0 {
		goto L2
	} else {
		goto L278
	}
L277:
	;
	goto L276
L278:
	;
	v1402 = v1228
	goto L1
L279:
	;
	v1283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	if int32(0) < v1283 {
		goto L282
	} else {
		goto L283
	}
L280:
	;
	goto L281
L281:
	;
	v1325 = F_wolfSSL_Malloc(m, int32(20))
	mBase = m.M
	v1326 = m.ExcPending
	if v1326 != 0 {
		goto L2
	} else {
		goto L291
	}
L282:
	;
	v1292 = v1283 + int32(1)
	goto L285
L283:
	;
	goto L284
L284:
	;
	v1319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v1319 == int32(0) {
		goto L5
	} else {
		goto L289
	}
L285:
	;
	v1299 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v1300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1299)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v1300
	F_wolfSSL_Free(m, v1299)
	mBase = m.M
	v1303 = m.ExcPending
	if v1303 != 0 {
		goto L2
	} else {
		goto L287
	}
L286:
	;
	goto L284
L287:
	;
	v1304 = int32(1)
	v1305 = v1292 - v1304
	if base.Ui32(v1304) < base.Ui32(v1305) {
		v1292 = v1305
		goto L285
	} else {
		goto L288
	}
L288:
	;
	goto L286
L289:
	;
	F_wolfSSL_Free(m, v1319)
	mBase = m.M
	v1323 = m.ExcPending
	if v1323 != 0 {
		goto L2
	} else {
		goto L290
	}
L290:
	;
	goto L5
L291:
	;
	if v1325 == int32(0) {
		goto L152
	} else {
		goto L292
	}
L292:
	;
	v1329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 4)))
	v1330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
	v1331 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 0, 4))) = v710 + v1331
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 16, 4))) = v1330
	v1336 = v1329 + (v1205 - v1331)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 12, 4))) = v1336
	v1338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4)))
	v1339 = v1338 + v1336
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 4))) = v1339
	v1341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1325)), 4, 4))) = v1341
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v1325
	v1344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 12, 4))) = v1344 + int32(1)
	v1348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if base.Ui32(v1339) < base.Ui32(v1348) {
		goto L196
	} else {
		goto L293
	}
L293:
	;
	goto L197
L294:
	;
	v1402 = int32(-125)
	goto L1
L295:
	;
	v1402 = int32(-140)
	goto L1
L296:
	;
	v1402 = int32(-140)
	goto L1
}
func F_GetSet(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v93 int32
	_ = v93
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v192 int32
	_ = v192
	v5 = int32(0)
	v14 = int32(-140)
	if l0 == v5 {
		v192 = v14
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v19 = v17 + int32(1)
		if base.Ui32(l3) < base.Ui32(v19) {
			v192 = v14
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v17)), 0, 1))))
			if v22 != int32(49) {
				v192 = v14
			} else {
				v26 = v17 + int32(2)
				if base.Ui32(l3) < base.Ui32(v26) {
					v192 = v14
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v19)), 0, 1))))
					v30 = base.I32_extend8_s(v29)
					if int32(0) <= v30 {
						v168 = v29
						v170 = v26
						if base.Ui32(l3) < base.Ui32(v168+v170) {
							v192 = v14
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
							v192 = v168
						}
					} else {
						v34 = v29 & int32(127)
						if v30 != int32(-128) {
							if v34 == int32(1) {
								v53 = v17 + int32(3)
								if base.Ui32(l3) < base.Ui32(v53) {
									v192 = v14
								} else {
									v55 = int32(128)
									v56 = v53
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v17 + v65 + int32(2)
										v73 = v65
										for {
											v83 = v73 - int32(4)
											if v83 != 0 {
												v73 = v83
												continue
											} else {
												break
											}
											break
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v93 = int32(8)
										v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
										if v58 == int32(0) {
											v139 = v97
										} else {
											v104 = v97
											v106 = v68
											v114 = l0 + v106
											v118 = v104
											v124 = v58
											for {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
												v130 = v127 | v118<<(uint(int32(8))%32)
												v131 = int32(1)
												v134 = v124 - v131
												if v134 != 0 {
													v114 = v114 + v131
													v118 = v130
													v124 = v134
													continue
												} else {
													break
												}
												break
											}
											v139 = v130
										}
									} else {
										v104 = int32(0)
										v106 = v26
										v114 = l0 + v106
										v118 = v104
										v124 = v58
										for {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v130 = v127 | v118<<(uint(int32(8))%32)
											v131 = int32(1)
											v134 = v124 - v131
											if v134 != 0 {
												v114 = v114 + v131
												v118 = v130
												v124 = v134
												continue
											} else {
												break
											}
											break
										}
										v139 = v130
									}
									v152 = v139
									v154 = v56
									v157 = v55
									if v152 < int32(0) {
										v192 = v14
									} else {
										if base.Ui32(v152) < base.Ui32(v157) {
											v192 = v14
										} else {
											v168 = v152
											v170 = v154
											if base.Ui32(l3) < base.Ui32(v168+v170) {
												v192 = v14
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
												v192 = v168
											}
										}
									}
								}
							} else {
								if base.Ui32(int32(4)) < base.Ui32(v34) {
									v192 = v14
								} else {
									v47 = int32(1) << (uint(v34<<(uint(int32(3))%32)-int32(8)) % 32)
									v48 = v26 + v34
									if base.Ui32(l3) < base.Ui32(v48) {
										v192 = v14
									} else {
										if v34 != 0 {
											v55 = v47
											v56 = v48
											v57 = int32(3)
											v58 = v29 & v57
											if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
												v65 = v29 & int32(124)
												v68 = v17 + v65 + int32(2)
												v73 = v65
												for {
													v83 = v73 - int32(4)
													if v83 != 0 {
														v73 = v83
														continue
													} else {
														break
													}
													break
												}
												v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
												v93 = int32(8)
												v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
												if v58 == int32(0) {
													v139 = v97
												} else {
													v104 = v97
													v106 = v68
													v114 = l0 + v106
													v118 = v104
													v124 = v58
													for {
														v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
														v130 = v127 | v118<<(uint(int32(8))%32)
														v131 = int32(1)
														v134 = v124 - v131
														if v134 != 0 {
															v114 = v114 + v131
															v118 = v130
															v124 = v134
															continue
														} else {
															break
														}
														break
													}
													v139 = v130
												}
											} else {
												v104 = int32(0)
												v106 = v26
												v114 = l0 + v106
												v118 = v104
												v124 = v58
												for {
													v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
													v130 = v127 | v118<<(uint(int32(8))%32)
													v131 = int32(1)
													v134 = v124 - v131
													if v134 != 0 {
														v114 = v114 + v131
														v118 = v130
														v124 = v134
														continue
													} else {
														break
													}
													break
												}
												v139 = v130
											}
											v152 = v139
											v154 = v56
											v157 = v55
										} else {
											v152 = int32(0)
											v154 = v26
											v157 = v47
										}
										if v152 < int32(0) {
											v192 = v14
										} else {
											if base.Ui32(v152) < base.Ui32(v157) {
												v192 = v14
											} else {
												v168 = v152
												v170 = v154
												if base.Ui32(l3) < base.Ui32(v168+v170) {
													v192 = v14
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
													v192 = v168
												}
											}
										}
									}
								}
							}
						} else {
							v47 = v5
							v48 = v26 + v34
							if base.Ui32(l3) < base.Ui32(v48) {
								v192 = v14
							} else {
								if v34 != 0 {
									v55 = v47
									v56 = v48
									v57 = int32(3)
									v58 = v29 & v57
									if base.Ui32(v57) <= base.Ui32(v34-int32(1)) {
										v65 = v29 & int32(124)
										v68 = v17 + v65 + int32(2)
										v73 = v65
										for {
											v83 = v73 - int32(4)
											if v83 != 0 {
												v73 = v83
												continue
											} else {
												break
											}
											break
										}
										v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v68-int32(4))), 0, 4)))
										v93 = int32(8)
										v97 = int32(base.Ui32((v87^base.I32_rotr(v87, int32(16)))&int32(-16711936))>>(uint(v93)%32)) ^ base.I32_rotr(v87, v93)
										if v58 == int32(0) {
											v139 = v97
										} else {
											v104 = v97
											v106 = v68
											v114 = l0 + v106
											v118 = v104
											v124 = v58
											for {
												v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
												v130 = v127 | v118<<(uint(int32(8))%32)
												v131 = int32(1)
												v134 = v124 - v131
												if v134 != 0 {
													v114 = v114 + v131
													v118 = v130
													v124 = v134
													continue
												} else {
													break
												}
												break
											}
											v139 = v130
										}
									} else {
										v104 = int32(0)
										v106 = v26
										v114 = l0 + v106
										v118 = v104
										v124 = v58
										for {
											v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 1))))
											v130 = v127 | v118<<(uint(int32(8))%32)
											v131 = int32(1)
											v134 = v124 - v131
											if v134 != 0 {
												v114 = v114 + v131
												v118 = v130
												v124 = v134
												continue
											} else {
												break
											}
											break
										}
										v139 = v130
									}
									v152 = v139
									v154 = v56
									v157 = v55
								} else {
									v152 = int32(0)
									v154 = v26
									v157 = v47
								}
								if v152 < int32(0) {
									v192 = v14
								} else {
									if base.Ui32(v152) < base.Ui32(v157) {
										v192 = v14
									} else {
										v168 = v152
										v170 = v154
										if base.Ui32(l3) < base.Ui32(v168+v170) {
											v192 = v14
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v168
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v170
											v192 = v168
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
	return v192
}
func F_GetShortInt(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v19 int32
	_ = v19
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	v5 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(48)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4))) = v5
	v12, v12__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v8, int32(24), v12, v12__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v5
	v19 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 1))) = uint8(v19)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4))) = v8 + int32(12)
	v29 = F_GetASN_Items(m, int32(15937800), v8+int32(16), int32(1), v5, l0, l1, l3)
	mBase = m.M
	if v29 == v5 {
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v32
		v34 = v32
	} else {
		v34 = v29
	}
	m.G0 = v8 + int32(48)
	return v34
}
func F_getopt_double_limit_value(m *base.Module, l0 float64, l1 int32, l2 int32) float64 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 float64
	_ = v13
	var v14 float64
	_ = v14
	var v18 int32
	_ = v18
	var v19 float64
	_ = v19
	var v20 int32
	_ = v20
	var v21 float64
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	v14 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
	v18 = base.F64_ne(v14, float64(0)) & base.F64_gt(l0, v14)
	if v18 != 0 {
		v19 = v14
	} else {
		v19 = l0
	}
	v20 = base.F64_lt(v19, v13)
	if v20 != 0 {
		v21 = v13
	} else {
		v21 = v19
	}
	v22 = v18 | v20
	if l2 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v22)
		m.G0 = v11 + int32(32)
		return v21
	} else {
		if v22 == int32(0) {
			m.G0 = v11 + int32(32)
			return v21
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(16))), 0, 8))) = v21
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v26
			*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 8))) = l0
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
			m.T0[v35].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8608918), v11)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return float64(0)
			} else {
				m.G0 = v11 + int32(32)
				return v21
			}
		}
	}
}
func F_getopt_ll_limit_value(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int64
	_ = v22
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v30 int64
	_ = v30
	var v32 int32
	_ = v32
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v44 int64
	_ = v44
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v52 int64
	_ = v52
	var v53 int64
	_ = v53
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v87 int32
	_ = v87
	v10 = m.G0
	v12 = v10 - int32(528)
	m.G0 = v12
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
	if base.Ui32(v15) <= base.Ui32(v14) {
		v18 = v14
	} else {
		v18 = v15
	}
	if l0 <= int64(0) {
		v29 = int32(0)
		v30 = l0
	} else {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
		v26 = base.B2i32(v22 != int64(0)) & base.B2i32(base.Ui64(v22) < base.Ui64(l0))
		if v26 != 0 {
			v27 = v22
		} else {
			v27 = l0
		}
		v29 = v26
		v30 = v27
	}
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	switch v32&int32(63) - int32(3) {
	case 0:
		if int64(2147483647) < v30 {
			v40 = int32(1)
		} else {
			v40 = v29
		}
		v41 = int64(2147483647)
		if v41 <= v30 {
			v44 = v41
		} else {
			v44 = v30
		}
		v53 = v44
		v54 = v40
	default:
		v53 = v30
		v54 = v29
	case 2:
		if int64(2147483647) < v30 {
			v48 = int32(1)
		} else {
			v48 = v29
		}
		v49 = int64(2147483647)
		if v49 <= v30 {
			v52 = v49
		} else {
			v52 = v30
		}
		v53 = v52
		v54 = v48
	}
	v55 = base.I64_rem_u_s(v53, base.I64_extend_i32_s(v18))
	v56 = v53 - v55
	v57 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
	if v57 < v56 {
		v59 = v56
	} else {
		v59 = v57
	}
	if l2 != 0 {
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(base.B2i32(l0 != v59))
		m.G0 = v12 + int32(528)
		return v59
	} else {
		if base.B2i32(l0 < v57)&base.B2i32(v56 < v57)|v54 == int32(0) {
			m.G0 = v12 + int32(528)
			return v59
		} else {
			v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18539780, 0, 4)))
			v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v72 = v12 + int32(272)
			v74 = F_longlong10_to_str(m, l0, v72, int32(-10))
			mBase = m.M
			v76 = v12 + int32(16)
			v78 = F_longlong10_to_str(m, v59, v76, int32(-10))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = v76
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v72
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v70
			m.T0[v69].(func(*base.Module, int32, int32, int32))(m, int32(1), int32(8509187), v12)
			mBase = m.M
			v87 = m.ExcPending
			if v87 != 0 {
				return int64(0)
			} else {
				m.G0 = v12 + int32(528)
				return v59
			}
		}
	}
}
func F_getpid(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(0)
	v11 = m.Wasix_32v1.Proc_id(m, v5+int32(12))
	mBase = m.M
	v13 = v11 & int32(65535)
	if v13 != 0 {
		v14 = m.G1
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v13
		v18 = int32(-1)
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4)))
		v18 = v17
	}
	m.G0 = v5 + int32(16)
	return v18
}
func F_group_concat_key_cmp_with_distinct_with_nulls(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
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
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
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
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v50 int32
	_ = v50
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
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 560, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 576, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 284, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32) int32)(m, v15)
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int32(0)
	} else {
		if v18 != 0 {
			v63 = v4
			return v63
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 196, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int32)(m, v15)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return int32(0)
			} else {
				if v24 == int32(0) {
					v63 = v4
					return v63
				} else {
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 12, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
					if base.Ui32(v29) < base.Ui32(v31) {
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 576, 4)))
						v53 = v28 - (v51 + v31)
						v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 268, 4)))
						v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v24, v53+(l1+v13), l2+v13+v53)
						mBase = m.M
						v61 = m.ExcPending
						if v61 != 0 {
							return int32(0)
						} else {
							v63 = v60
							return v63
						}
					} else {
						if base.Ui32(v28) < base.Ui32(v29) {
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 576, 4)))
							v53 = v28 - (v51 + v31)
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 268, 4)))
							v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v24, v53+(l1+v13), l2+v13+v53)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								return int32(0)
							} else {
								v63 = v60
								return v63
							}
						} else {
							v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 102, 1))))
							v35 = v29 - v31
							v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v35)), 0, 1))))
							v38 = v34 & v37
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v35)), 0, 1))))
							if v40&v34 != 0 {
								if v38 != 0 {
									v44 = int32(0)
								} else {
									v44 = int32(-1)
								}
								return v44
							} else {
								if v38 != 0 {
									v63 = int32(1)
									return v63
								} else {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 576, 4)))
									v53 = v28 - (v51 + v31)
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 268, 4)))
									v60 = m.T0[v59].(func(*base.Module, int32, int32, int32) int32)(m, v24, v53+(l1+v13), l2+v13+v53)
									mBase = m.M
									v61 = m.ExcPending
									if v61 != 0 {
										return int32(0)
									} else {
										v63 = v60
										return v63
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
