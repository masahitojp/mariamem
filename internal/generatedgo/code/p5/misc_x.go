package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_XXH3_len_129to240_64b(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v39 int64
	_ = v39
	var v45 int64
	_ = v45
	var v46 int64
	_ = v46
	var v48 int64
	_ = v48
	var v51 int64
	_ = v51
	var v52 int64
	_ = v52
	var v54 int64
	_ = v54
	var v55 int64
	_ = v55
	var v59 int64
	_ = v59
	var v66 int64
	_ = v66
	var v78 int32
	_ = v78
	var v79 int64
	_ = v79
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v96 int64
	_ = v96
	var v99 int64
	_ = v99
	var v100 int64
	_ = v100
	var v102 int64
	_ = v102
	var v103 int64
	_ = v103
	var v107 int64
	_ = v107
	var v114 int64
	_ = v114
	var v126 int32
	_ = v126
	var v127 int64
	_ = v127
	var v128 int64
	_ = v128
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v141 int64
	_ = v141
	var v142 int64
	_ = v142
	var v144 int64
	_ = v144
	var v147 int64
	_ = v147
	var v148 int64
	_ = v148
	var v150 int64
	_ = v150
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v162 int64
	_ = v162
	var v174 int32
	_ = v174
	var v175 int64
	_ = v175
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v181 int64
	_ = v181
	var v183 int64
	_ = v183
	var v189 int64
	_ = v189
	var v190 int64
	_ = v190
	var v192 int64
	_ = v192
	var v195 int64
	_ = v195
	var v196 int64
	_ = v196
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v203 int64
	_ = v203
	var v210 int64
	_ = v210
	var v222 int32
	_ = v222
	var v223 int64
	_ = v223
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v227 int64
	_ = v227
	var v228 int64
	_ = v228
	var v229 int64
	_ = v229
	var v231 int64
	_ = v231
	var v237 int64
	_ = v237
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v243 int64
	_ = v243
	var v244 int64
	_ = v244
	var v246 int64
	_ = v246
	var v247 int64
	_ = v247
	var v251 int64
	_ = v251
	var v258 int64
	_ = v258
	var v270 int32
	_ = v270
	var v271 int64
	_ = v271
	var v272 int64
	_ = v272
	var v274 int64
	_ = v274
	var v275 int64
	_ = v275
	var v276 int64
	_ = v276
	var v277 int64
	_ = v277
	var v279 int64
	_ = v279
	var v285 int64
	_ = v285
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v291 int64
	_ = v291
	var v292 int64
	_ = v292
	var v294 int64
	_ = v294
	var v295 int64
	_ = v295
	var v299 int64
	_ = v299
	var v306 int64
	_ = v306
	var v318 int32
	_ = v318
	var v319 int64
	_ = v319
	var v320 int64
	_ = v320
	var v322 int64
	_ = v322
	var v323 int64
	_ = v323
	var v324 int64
	_ = v324
	var v325 int64
	_ = v325
	var v327 int64
	_ = v327
	var v333 int64
	_ = v333
	var v334 int64
	_ = v334
	var v336 int64
	_ = v336
	var v339 int64
	_ = v339
	var v340 int64
	_ = v340
	var v342 int64
	_ = v342
	var v343 int64
	_ = v343
	var v347 int64
	_ = v347
	var v354 int64
	_ = v354
	var v366 int32
	_ = v366
	var v367 int64
	_ = v367
	var v368 int64
	_ = v368
	var v370 int64
	_ = v370
	var v371 int64
	_ = v371
	var v372 int64
	_ = v372
	var v373 int64
	_ = v373
	var v375 int64
	_ = v375
	var v381 int64
	_ = v381
	var v382 int64
	_ = v382
	var v384 int64
	_ = v384
	var v387 int64
	_ = v387
	var v388 int64
	_ = v388
	var v390 int64
	_ = v390
	var v391 int64
	_ = v391
	var v395 int64
	_ = v395
	var v402 int64
	_ = v402
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v418 int64
	_ = v418
	var v419 int64
	_ = v419
	var v421 int64
	_ = v421
	var v422 int64
	_ = v422
	var v425 int64
	_ = v425
	var v426 int64
	_ = v426
	var v428 int64
	_ = v428
	var v434 int64
	_ = v434
	var v435 int64
	_ = v435
	var v437 int64
	_ = v437
	var v440 int64
	_ = v440
	var v441 int64
	_ = v441
	var v443 int64
	_ = v443
	var v444 int64
	_ = v444
	var v448 int64
	_ = v448
	var v455 int64
	_ = v455
	var v469 int64
	_ = v469
	var v473 int64
	_ = v473
	var v477 int64
	_ = v477
	var v481 int64
	_ = v481
	var v485 int64
	_ = v485
	var v489 int64
	_ = v489
	var v493 int64
	_ = v493
	var v497 int64
	_ = v497
	var v500 int64
	_ = v500
	var v505 int64
	_ = v505
	var v509 int64
	_ = v509
	var v511 int64
	_ = v511
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v518 int64
	_ = v518
	var v521 int64
	_ = v521
	var v523 int64
	_ = v523
	var v524 int64
	_ = v524
	var v525 int64
	_ = v525
	var v528 int64
	_ = v528
	var v530 int64
	_ = v530
	var v536 int64
	_ = v536
	var v537 int64
	_ = v537
	var v539 int64
	_ = v539
	var v542 int64
	_ = v542
	var v543 int64
	_ = v543
	var v545 int64
	_ = v545
	var v546 int64
	_ = v546
	var v550 int64
	_ = v550
	var v557 int64
	_ = v557
	var v568 int64
	_ = v568
	var v571 int64
	_ = v571
	var v575 int32
	_ = v575
	var v576 int64
	_ = v576
	var v579 int64
	_ = v579
	var v581 int64
	_ = v581
	var v582 int64
	_ = v582
	var v583 int64
	_ = v583
	var v586 int64
	_ = v586
	var v588 int64
	_ = v588
	var v594 int64
	_ = v594
	var v595 int64
	_ = v595
	var v597 int64
	_ = v597
	var v600 int64
	_ = v600
	var v601 int64
	_ = v601
	var v603 int64
	_ = v603
	var v604 int64
	_ = v604
	var v608 int64
	_ = v608
	var v615 int64
	_ = v615
	var v626 int64
	_ = v626
	var v629 int64
	_ = v629
	var v633 int32
	_ = v633
	var v634 int64
	_ = v634
	var v637 int64
	_ = v637
	var v639 int64
	_ = v639
	var v640 int64
	_ = v640
	var v641 int64
	_ = v641
	var v644 int64
	_ = v644
	var v646 int64
	_ = v646
	var v652 int64
	_ = v652
	var v653 int64
	_ = v653
	var v655 int64
	_ = v655
	var v658 int64
	_ = v658
	var v659 int64
	_ = v659
	var v661 int64
	_ = v661
	var v662 int64
	_ = v662
	var v666 int64
	_ = v666
	var v673 int64
	_ = v673
	var v684 int64
	_ = v684
	var v687 int64
	_ = v687
	var v691 int32
	_ = v691
	var v692 int64
	_ = v692
	var v695 int64
	_ = v695
	var v697 int64
	_ = v697
	var v698 int64
	_ = v698
	var v699 int64
	_ = v699
	var v702 int64
	_ = v702
	var v704 int64
	_ = v704
	var v710 int64
	_ = v710
	var v711 int64
	_ = v711
	var v713 int64
	_ = v713
	var v716 int64
	_ = v716
	var v717 int64
	_ = v717
	var v719 int64
	_ = v719
	var v720 int64
	_ = v720
	var v724 int64
	_ = v724
	var v731 int64
	_ = v731
	var v742 int64
	_ = v742
	var v745 int64
	_ = v745
	var v749 int32
	_ = v749
	var v750 int64
	_ = v750
	var v753 int64
	_ = v753
	var v755 int64
	_ = v755
	var v756 int64
	_ = v756
	var v757 int64
	_ = v757
	var v760 int64
	_ = v760
	var v762 int64
	_ = v762
	var v768 int64
	_ = v768
	var v769 int64
	_ = v769
	var v771 int64
	_ = v771
	var v774 int64
	_ = v774
	var v775 int64
	_ = v775
	var v777 int64
	_ = v777
	var v778 int64
	_ = v778
	var v782 int64
	_ = v782
	var v789 int64
	_ = v789
	var v800 int64
	_ = v800
	var v803 int64
	_ = v803
	var v807 int32
	_ = v807
	var v808 int64
	_ = v808
	var v811 int64
	_ = v811
	var v813 int64
	_ = v813
	var v814 int64
	_ = v814
	var v815 int64
	_ = v815
	var v818 int64
	_ = v818
	var v820 int64
	_ = v820
	var v826 int64
	_ = v826
	var v827 int64
	_ = v827
	var v829 int64
	_ = v829
	var v832 int64
	_ = v832
	var v833 int64
	_ = v833
	var v835 int64
	_ = v835
	var v836 int64
	_ = v836
	var v840 int64
	_ = v840
	var v847 int64
	_ = v847
	var v858 int64
	_ = v858
	var v861 int64
	_ = v861
	var v864 int64
	_ = v864
	var v867 int64
	_ = v867
	var v869 int64
	_ = v869
	var v870 int64
	_ = v870
	var v871 int64
	_ = v871
	var v874 int64
	_ = v874
	var v876 int64
	_ = v876
	var v882 int64
	_ = v882
	var v883 int64
	_ = v883
	var v885 int64
	_ = v885
	var v888 int64
	_ = v888
	var v889 int64
	_ = v889
	var v891 int64
	_ = v891
	var v892 int64
	_ = v892
	var v896 int64
	_ = v896
	var v903 int64
	_ = v903
	var v914 int64
	_ = v914
	var v922 int64
	_ = v922
	var v926 int64
	_ = v926
	var v931 int64
	_ = v931
	v6 = int64(0)
	v25 = m.G0
	v27 = v25 - int32(256)
	m.G0 = v27
	v30 = v27 + int32(240)
	v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8)))
	v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 8)))
	v34 = v31 ^ (v32 - l3)
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v39 = v36 ^ (v37 + l3)
	v45 = int64(32)
	v46 = int64(base.Ui64(v39) >> (uint(v45) % 64))
	v48 = int64(base.Ui64(v34) >> (uint(v45) % 64))
	v51 = int64(4294967295)
	v52 = v39 & v51
	v54 = v34 & v51
	v55 = v52 * v54
	v59 = int64(base.Ui64(v55)>>(uint(v45)%64)) + v52*v48
	v66 = v54*v46 + v59&v51
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 8))) = v34*v6 + v6*v39 + v46*v48 + int64(base.Ui64(v59)>>(uint(v45)%64)) + int64(base.Ui64(v66)>>(uint(v45)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 8))) = v55&v51 | v66<<(uint(v45)%64)
	v78 = v27 + int32(224)
	v79 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 8)))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 8)))
	v82 = v79 ^ (v80 - l3)
	v83 = int64(0)
	v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
	v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
	v87 = v84 ^ (v85 + l3)
	v93 = int64(32)
	v94 = int64(base.Ui64(v87) >> (uint(v93) % 64))
	v96 = int64(base.Ui64(v82) >> (uint(v93) % 64))
	v99 = int64(4294967295)
	v100 = v87 & v99
	v102 = v82 & v99
	v103 = v100 * v102
	v107 = int64(base.Ui64(v103)>>(uint(v93)%64)) + v100*v96
	v114 = v102*v94 + v107&v99
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 8))) = v82*v83 + v83*v87 + v94*v96 + int64(base.Ui64(v107)>>(uint(v93)%64)) + int64(base.Ui64(v114)>>(uint(v93)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 8))) = v103&v99 | v114<<(uint(v93)%64)
	v126 = v27 + int32(208)
	v127 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v128 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8)))
	v130 = v127 ^ (v128 - l3)
	v131 = int64(0)
	v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	v133 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	v135 = v132 ^ (v133 + l3)
	v141 = int64(32)
	v142 = int64(base.Ui64(v135) >> (uint(v141) % 64))
	v144 = int64(base.Ui64(v130) >> (uint(v141) % 64))
	v147 = int64(4294967295)
	v148 = v135 & v147
	v150 = v130 & v147
	v151 = v148 * v150
	v155 = int64(base.Ui64(v151)>>(uint(v141)%64)) + v148*v144
	v162 = v150*v142 + v155&v147
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 8))) = v130*v131 + v131*v135 + v142*v144 + int64(base.Ui64(v155)>>(uint(v141)%64)) + int64(base.Ui64(v162)>>(uint(v141)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = v151&v147 | v162<<(uint(v141)%64)
	v174 = v27 + int32(192)
	v175 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
	v176 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 8)))
	v178 = v175 ^ (v176 - l3)
	v179 = int64(0)
	v180 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
	v181 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 8)))
	v183 = v180 ^ (v181 + l3)
	v189 = int64(32)
	v190 = int64(base.Ui64(v183) >> (uint(v189) % 64))
	v192 = int64(base.Ui64(v178) >> (uint(v189) % 64))
	v195 = int64(4294967295)
	v196 = v183 & v195
	v198 = v178 & v195
	v199 = v196 * v198
	v203 = int64(base.Ui64(v199)>>(uint(v189)%64)) + v196*v192
	v210 = v198*v190 + v203&v195
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 8, 8))) = v178*v179 + v179*v183 + v190*v192 + int64(base.Ui64(v203)>>(uint(v189)%64)) + int64(base.Ui64(v210)>>(uint(v189)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 8))) = v199&v195 | v210<<(uint(v189)%64)
	v222 = v27 + int32(176)
	v223 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
	v224 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 72, 8)))
	v226 = v223 ^ (v224 - l3)
	v227 = int64(0)
	v228 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
	v229 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 64, 8)))
	v231 = v228 ^ (v229 + l3)
	v237 = int64(32)
	v238 = int64(base.Ui64(v231) >> (uint(v237) % 64))
	v240 = int64(base.Ui64(v226) >> (uint(v237) % 64))
	v243 = int64(4294967295)
	v244 = v231 & v243
	v246 = v226 & v243
	v247 = v244 * v246
	v251 = int64(base.Ui64(v247)>>(uint(v237)%64)) + v244*v240
	v258 = v246*v238 + v251&v243
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 8, 8))) = v226*v227 + v227*v231 + v238*v240 + int64(base.Ui64(v251)>>(uint(v237)%64)) + int64(base.Ui64(v258)>>(uint(v237)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 8))) = v247&v243 | v258<<(uint(v237)%64)
	v270 = v27 + int32(160)
	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
	v272 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 88, 8)))
	v274 = v271 ^ (v272 - l3)
	v275 = int64(0)
	v276 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
	v277 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 80, 8)))
	v279 = v276 ^ (v277 + l3)
	v285 = int64(32)
	v286 = int64(base.Ui64(v279) >> (uint(v285) % 64))
	v288 = int64(base.Ui64(v274) >> (uint(v285) % 64))
	v291 = int64(4294967295)
	v292 = v279 & v291
	v294 = v274 & v291
	v295 = v292 * v294
	v299 = int64(base.Ui64(v295)>>(uint(v285)%64)) + v292*v288
	v306 = v294*v286 + v299&v291
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 8, 8))) = v274*v275 + v275*v279 + v286*v288 + int64(base.Ui64(v299)>>(uint(v285)%64)) + int64(base.Ui64(v306)>>(uint(v285)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v270)), 0, 8))) = v295&v291 | v306<<(uint(v285)%64)
	v318 = v27 + int32(144)
	v319 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	v320 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 104, 8)))
	v322 = v319 ^ (v320 - l3)
	v323 = int64(0)
	v324 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
	v325 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 96, 8)))
	v327 = v324 ^ (v325 + l3)
	v333 = int64(32)
	v334 = int64(base.Ui64(v327) >> (uint(v333) % 64))
	v336 = int64(base.Ui64(v322) >> (uint(v333) % 64))
	v339 = int64(4294967295)
	v340 = v327 & v339
	v342 = v322 & v339
	v343 = v340 * v342
	v347 = int64(base.Ui64(v343)>>(uint(v333)%64)) + v340*v336
	v354 = v342*v334 + v347&v339
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 8, 8))) = v322*v323 + v323*v327 + v334*v336 + int64(base.Ui64(v347)>>(uint(v333)%64)) + int64(base.Ui64(v354)>>(uint(v333)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v318)), 0, 8))) = v343&v339 | v354<<(uint(v333)%64)
	v366 = v27 + int32(128)
	v367 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
	v368 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 120, 8)))
	v370 = v367 ^ (v368 - l3)
	v371 = int64(0)
	v372 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v373 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 112, 8)))
	v375 = v372 ^ (v373 + l3)
	v381 = int64(32)
	v382 = int64(base.Ui64(v375) >> (uint(v381) % 64))
	v384 = int64(base.Ui64(v370) >> (uint(v381) % 64))
	v387 = int64(4294967295)
	v388 = v375 & v387
	v390 = v370 & v387
	v391 = v388 * v390
	v395 = int64(base.Ui64(v391)>>(uint(v381)%64)) + v388*v384
	v402 = v390*v382 + v395&v387
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 8, 8))) = v370*v371 + v371*v375 + v382*v384 + int64(base.Ui64(v395)>>(uint(v381)%64)) + int64(base.Ui64(v402)>>(uint(v381)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 0, 8))) = v391&v387 | v402<<(uint(v381)%64)
	v414 = v27 + int32(112)
	v415 = l0 + l1
	v418 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415-int32(8))), 0, 8)))
	v419 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 127, 8)))
	v421 = v418 ^ (v419 - l3)
	v422 = int64(0)
	v425 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415-int32(16))), 0, 8)))
	v426 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 119, 8)))
	v428 = v425 ^ (v426 + l3)
	v434 = int64(32)
	v435 = int64(base.Ui64(v428) >> (uint(v434) % 64))
	v437 = int64(base.Ui64(v421) >> (uint(v434) % 64))
	v440 = int64(4294967295)
	v441 = v428 & v440
	v443 = v421 & v440
	v444 = v441 * v443
	v448 = int64(base.Ui64(v444)>>(uint(v434)%64)) + v441*v437
	v455 = v443*v435 + v448&v440
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 8, 8))) = v421*v422 + v422*v428 + v435*v437 + int64(base.Ui64(v448)>>(uint(v434)%64)) + int64(base.Ui64(v455)>>(uint(v434)%64))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v414)), 0, 8))) = v444&v440 | v455<<(uint(v434)%64)
	v469 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 248, 8)))
	v473 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 232, 8)))
	v477 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 216, 8)))
	v481 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 200, 8)))
	v485 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 184, 8)))
	v489 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 168, 8)))
	v493 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 152, 8)))
	v497 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 136, 8)))
	v500 = base.I64_extend_i32_u(l1)*int64(-7046029288634856825) + (v469 ^ v39*v34) + (v473 ^ v82*v87) + (v477 ^ v130*v135) + (v481 ^ v178*v183) + (v485 ^ v226*v231) + (v489 ^ v274*v279) + (v493 ^ v322*v327) + (v497 ^ v370*v375)
	v505 = (int64(base.Ui64(v500)>>(uint(int64(37))%64)) ^ v500) * int64(1609587791953885689)
	v509 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 120, 8)))
	v511 = v509 ^ v421*v428
	v513 = int32(base.Ui32(l1) >> (uint(int32(4)) % 32))
	if v513 == int32(8) {
		v922 = v511
	} else {
		v517 = v27 + int32(96)
		v518 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 8)))
		v521 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(11))), 0, 8)))
		v523 = v518 ^ (v521 - l3)
		v524 = int64(0)
		v525 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 8)))
		v528 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(3))), 0, 8)))
		v530 = v525 ^ (v528 + l3)
		v536 = int64(32)
		v537 = int64(base.Ui64(v530) >> (uint(v536) % 64))
		v539 = int64(base.Ui64(v523) >> (uint(v536) % 64))
		v542 = int64(4294967295)
		v543 = v530 & v542
		v545 = v523 & v542
		v546 = v543 * v545
		v550 = int64(base.Ui64(v546)>>(uint(v536)%64)) + v543*v539
		v557 = v545*v537 + v550&v542
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 8, 8))) = v523*v524 + v524*v530 + v537*v539 + int64(base.Ui64(v550)>>(uint(v536)%64)) + int64(base.Ui64(v557)>>(uint(v536)%64))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 8))) = v546&v542 | v557<<(uint(v536)%64)
		v568 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 104, 8)))
		v571 = v568 ^ v523*v530 + v511
		if v513 == int32(9) {
			v922 = v571
		} else {
			v575 = v27 + int32(80)
			v576 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 152, 8)))
			v579 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(27))), 0, 8)))
			v581 = v576 ^ (v579 - l3)
			v582 = int64(0)
			v583 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 144, 8)))
			v586 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(19))), 0, 8)))
			v588 = v583 ^ (v586 + l3)
			v594 = int64(32)
			v595 = int64(base.Ui64(v588) >> (uint(v594) % 64))
			v597 = int64(base.Ui64(v581) >> (uint(v594) % 64))
			v600 = int64(4294967295)
			v601 = v588 & v600
			v603 = v581 & v600
			v604 = v601 * v603
			v608 = int64(base.Ui64(v604)>>(uint(v594)%64)) + v601*v597
			v615 = v603*v595 + v608&v600
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 8, 8))) = v581*v582 + v582*v588 + v595*v597 + int64(base.Ui64(v608)>>(uint(v594)%64)) + int64(base.Ui64(v615)>>(uint(v594)%64))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v575)), 0, 8))) = v604&v600 | v615<<(uint(v594)%64)
			v626 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 88, 8)))
			v629 = v626 ^ v581*v588 + v571
			if v513 == int32(10) {
				v922 = v629
			} else {
				v633 = v27 - int32(-64)
				v634 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 168, 8)))
				v637 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(43))), 0, 8)))
				v639 = v634 ^ (v637 - l3)
				v640 = int64(0)
				v641 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 8)))
				v644 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(35))), 0, 8)))
				v646 = v641 ^ (v644 + l3)
				v652 = int64(32)
				v653 = int64(base.Ui64(v646) >> (uint(v652) % 64))
				v655 = int64(base.Ui64(v639) >> (uint(v652) % 64))
				v658 = int64(4294967295)
				v659 = v646 & v658
				v661 = v639 & v658
				v662 = v659 * v661
				v666 = int64(base.Ui64(v662)>>(uint(v652)%64)) + v659*v655
				v673 = v661*v653 + v666&v658
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 8, 8))) = v639*v640 + v640*v646 + v653*v655 + int64(base.Ui64(v666)>>(uint(v652)%64)) + int64(base.Ui64(v673)>>(uint(v652)%64))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v633)), 0, 8))) = v662&v658 | v673<<(uint(v652)%64)
				v684 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 72, 8)))
				v687 = v684 ^ v639*v646 + v629
				if v513 == int32(11) {
					v922 = v687
				} else {
					v691 = v27 + int32(48)
					v692 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 8)))
					v695 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(59))), 0, 8)))
					v697 = v692 ^ (v695 - l3)
					v698 = int64(0)
					v699 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 176, 8)))
					v702 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(51))), 0, 8)))
					v704 = v699 ^ (v702 + l3)
					v710 = int64(32)
					v711 = int64(base.Ui64(v704) >> (uint(v710) % 64))
					v713 = int64(base.Ui64(v697) >> (uint(v710) % 64))
					v716 = int64(4294967295)
					v717 = v704 & v716
					v719 = v697 & v716
					v720 = v717 * v719
					v724 = int64(base.Ui64(v720)>>(uint(v710)%64)) + v717*v713
					v731 = v719*v711 + v724&v716
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 8, 8))) = v697*v698 + v698*v704 + v711*v713 + int64(base.Ui64(v724)>>(uint(v710)%64)) + int64(base.Ui64(v731)>>(uint(v710)%64))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 8))) = v720&v716 | v731<<(uint(v710)%64)
					v742 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 56, 8)))
					v745 = v742 ^ v697*v704 + v687
					if v513 == int32(12) {
						v922 = v745
					} else {
						v749 = v27 + int32(32)
						v750 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
						v753 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(75))), 0, 8)))
						v755 = v750 ^ (v753 - l3)
						v756 = int64(0)
						v757 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 8)))
						v760 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(67))), 0, 8)))
						v762 = v757 ^ (v760 + l3)
						v768 = int64(32)
						v769 = int64(base.Ui64(v762) >> (uint(v768) % 64))
						v771 = int64(base.Ui64(v755) >> (uint(v768) % 64))
						v774 = int64(4294967295)
						v775 = v762 & v774
						v777 = v755 & v774
						v778 = v775 * v777
						v782 = int64(base.Ui64(v778)>>(uint(v768)%64)) + v775*v771
						v789 = v777*v769 + v782&v774
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 8, 8))) = v755*v756 + v756*v762 + v769*v771 + int64(base.Ui64(v782)>>(uint(v768)%64)) + int64(base.Ui64(v789)>>(uint(v768)%64))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v749)), 0, 8))) = v778&v774 | v789<<(uint(v768)%64)
						v800 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 40, 8)))
						v803 = v800 ^ v755*v762 + v745
						if v513 == int32(13) {
							v922 = v803
						} else {
							v807 = v27 + int32(16)
							v808 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 216, 8)))
							v811 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(91))), 0, 8)))
							v813 = v808 ^ (v811 - l3)
							v814 = int64(0)
							v815 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 8)))
							v818 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(83))), 0, 8)))
							v820 = v815 ^ (v818 + l3)
							v826 = int64(32)
							v827 = int64(base.Ui64(v820) >> (uint(v826) % 64))
							v829 = int64(base.Ui64(v813) >> (uint(v826) % 64))
							v832 = int64(4294967295)
							v833 = v820 & v832
							v835 = v813 & v832
							v836 = v833 * v835
							v840 = int64(base.Ui64(v836)>>(uint(v826)%64)) + v833*v829
							v847 = v835*v827 + v840&v832
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 8, 8))) = v813*v814 + v814*v820 + v827*v829 + int64(base.Ui64(v840)>>(uint(v826)%64)) + int64(base.Ui64(v847)>>(uint(v826)%64))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v807)), 0, 8))) = v836&v832 | v847<<(uint(v826)%64)
							v858 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 24, 8)))
							v861 = v858 ^ v813*v820 + v803
							if v513 == int32(14) {
								v922 = v861
							} else {
								v864 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8)))
								v867 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(107))), 0, 8)))
								v869 = v864 ^ (v867 - l3)
								v870 = int64(0)
								v871 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
								v874 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(99))), 0, 8)))
								v876 = v871 ^ (v874 + l3)
								v882 = int64(32)
								v883 = int64(base.Ui64(v876) >> (uint(v882) % 64))
								v885 = int64(base.Ui64(v869) >> (uint(v882) % 64))
								v888 = int64(4294967295)
								v889 = v876 & v888
								v891 = v869 & v888
								v892 = v889 * v891
								v896 = int64(base.Ui64(v892)>>(uint(v882)%64)) + v889*v885
								v903 = v891*v883 + v896&v888
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8))) = v869*v870 + v870*v876 + v883*v885 + int64(base.Ui64(v896)>>(uint(v882)%64)) + int64(base.Ui64(v903)>>(uint(v882)%64))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = v892&v888 | v903<<(uint(v882)%64)
								v914 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 8, 8)))
								v922 = v914 ^ v876*v869 + v861
							}
						}
					}
				}
			}
		}
	}
	m.G0 = v27 + int32(256)
	v926 = v922 + (int64(base.Ui64(v505)>>(uint(int64(32))%64)) ^ v505)
	v931 = (int64(base.Ui64(v926)>>(uint(int64(37))%64)) ^ v926) * int64(1609587791953885689)
	return int64(base.Ui64(v931)>>(uint(int64(32))%64)) ^ v931
}
