package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z28compare_table_with_partitionP3THDP5TABLES2_P17partition_elementj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v17 int64
	_ = v17
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v35 int32
	_ = v35
	var v120 int32
	_ = v120
	var v143 int64
	_ = v143
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161, v161__h uint64
	_, _ = v161, v161__h
	var v166 int64
	_ = v166
	var v175 int32
	_ = v175
	var v200 int32
	_ = v200
	var v237 int32
	_ = v237
	var v238 int64
	_ = v238
	var v240 int64
	_ = v240
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v254 int64
	_ = v254
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v262 int32
	_ = v262
	var v264 int32
	_ = v264
	var v268 int32
	_ = v268
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v314 int32
	_ = v314
	var v315 int32
	_ = v315
	var v319 int32
	_ = v319
	var v322 int32
	_ = v322
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v326 int64
	_ = v326
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v351 int32
	_ = v351
	var v353 int32
	_ = v353
	var v354 int32
	_ = v354
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v376 int32
	_ = v376
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v403 int32
	_ = v403
	var v414 int32
	_ = v414
	var v417 int32
	_ = v417
	var v418 int32
	_ = v418
	var v430 int32
	_ = v430
	var v441 int32
	_ = v441
	var v444 int32
	_ = v444
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v451 int32
	_ = v451
	var v453 int32
	_ = v453
	var v454 int32
	_ = v454
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v474 int32
	_ = v474
	var v477 int32
	_ = v477
	var v479 int32
	_ = v479
	var v481 int32
	_ = v481
	var v488 int32
	_ = v488
	var v491 int32
	_ = v491
	var v492 int32
	_ = v492
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v509 int32
	_ = v509
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v529 int32
	_ = v529
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v536 int32
	_ = v536
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v542 int32
	_ = v542
	var v546 int32
	_ = v546
	var v552 int64
	_ = v552
	var v554 int64
	_ = v554
	var v557 int64
	_ = v557
	var v564 int32
	_ = v564
	var v565 int32
	_ = v565
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v580 int32
	_ = v580
	var v592 int32
	_ = v592
	var v603 int32
	_ = v603
	var v604 int32
	_ = v604
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v613 int32
	_ = v613
	var v614 int32
	_ = v614
	var v616 int32
	_ = v616
	var v617 int32
	_ = v617
	var v620 int32
	_ = v620
	var v625 int32
	_ = v625
	var v641 int32
	_ = v641
	var v650 int32
	_ = v650
	var v666 int32
	_ = v666
	var v670 int32
	_ = v670
	var v678 int32
	_ = v678
	var v694 int32
	_ = v694
	var v696 int32
	_ = v696
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v705 int32
	_ = v705
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v711 int32
	_ = v711
	var v712 int32
	_ = v712
	var v714 int32
	_ = v714
	var v719 int32
	_ = v719
	var v724 int32
	_ = v724
	var v730 int32
	_ = v730
	var v738 int32
	_ = v738
	var v752 int32
	_ = v752
	var v753 int32
	_ = v753
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v760 int32
	_ = v760
	var v761 int32
	_ = v761
	var v763 int32
	_ = v763
	var v767 int32
	_ = v767
	var v775 int32
	_ = v775
	var v789 int32
	_ = v789
	var v790 int32
	_ = v790
	var v792 int32
	_ = v792
	var v793 int32
	_ = v793
	var v796 int32
	_ = v796
	var v798 int32
	_ = v798
	var v800 int32
	_ = v800
	var v803 int32
	_ = v803
	var v807 int32
	_ = v807
	var v809 int32
	_ = v809
	var v812 int32
	_ = v812
	var v817 int32
	_ = v817
	var v841 int32
	_ = v841
	var v856 int32
	_ = v856
	var v863 int32
	_ = v863
	var v870 int32
	_ = v870
	var v886 int32
	_ = v886
	var v892 int32
	_ = v892
	var v893 int32
	_ = v893
	var v894 int32
	_ = v894
	var v899 int32
	_ = v899
	var v900 int32
	_ = v900
	var v901 int32
	_ = v901
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v908 int32
	_ = v908
	var v913 int32
	_ = v913
	var v918 int32
	_ = v918
	var v924 int32
	_ = v924
	var v927 int32
	_ = v927
	var v949 int32
	_ = v949
	var v975 int32
	_ = v975
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v983 int32
	_ = v983
	var v986 int32
	_ = v986
	var v987 int32
	_ = v987
	var v988 int32
	_ = v988
	var v989 int32
	_ = v989
	var v990 int32
	_ = v990
	var v993 int32
	_ = v993
	var v996 int32
	_ = v996
	var v997 int32
	_ = v997
	var v998 int32
	_ = v998
	var v1007 int32
	_ = v1007
	var v1008 int32
	_ = v1008
	var v1009 int32
	_ = v1009
	var v1018 int32
	_ = v1018
	var v1019 int32
	_ = v1019
	var v1020 int32
	_ = v1020
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1030 int32
	_ = v1030
	var v1032 int64
	_ = v1032
	var v1034 int32
	_ = v1034
	var v1035 int64
	_ = v1035
	var v1036 int32
	_ = v1036
	var v1047 int32
	_ = v1047
	var v1048 int32
	_ = v1048
	var v1049 int64
	_ = v1049
	var v1050 int64
	_ = v1050
	var v1058 int32
	_ = v1058
	var v1063 int32
	_ = v1063
	var v1065 int32
	_ = v1065
	var v1081 int32
	_ = v1081
	var v1086 int32
	_ = v1086
	var v1090 int32
	_ = v1090
	var v1112 int32
	_ = v1112
	var v1145 int32
	_ = v1145
	v6 = int32(0)
	v17 = int64(0)
	v21 = m.G0
	v23 = v21 - int32(4192)
	m.G0 = v23
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3320, 4))) = v6
	v27, v27__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(3296), v27, v27__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3332, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3316, 4))) = v23 + int32(3312)
	v35 = int32(18586424)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3312, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3344, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3328, 4))) = v23 + int32(3324)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3324, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3356, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3340, 4))) = v23 + int32(3336)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3336, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3352, 4))) = v23 + int32(3348)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3348, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3384, 4))) = v6
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3368, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3364, 4))) = v23 + int32(3360)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3360, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3396, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3380, 4))) = v23 + int32(3376)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3376, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3428, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3392, 4))) = v23 + int32(3388)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3388, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3416, 4))) = v6
	base.Simd_p_v128_store(m, v23, int32(3400), v27, v27__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3444, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3424, 4))) = v23 + int32(3420)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3420, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3456, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3440, 4))) = v23 + int32(3436)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3436, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3468, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3452, 4))) = v23 + int32(3448)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3448, 4))) = v35
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3480, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3464, 4))) = v23 + int32(3460)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3460, 4))) = v35
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3484, 8))) = int64(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3476, 4))) = v23 + int32(3472)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3472, 4))) = v35
	v120 = v23 + int32(56)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1304, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 582, 1))) = uint8(v6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1504, 4))) = v6
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1108, 1))) = uint8(v6)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 1308, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 584, 8))) = v17
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 591, 4))) = v6
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16786520, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 60, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 52, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 44, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 36, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 20, 8))) = v143
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 12, 8))) = v143
	goto L1
L1:
	;
	v150 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 55, 1))) = uint8(v150)
	v155 = int32(216)
	base.MemoryFill(m, v23+int32(3496), v150, v155)
	v157 = int32(11)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3716, 4))) = v157
	v159 = int32(8777533)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3712, 4))) = v159
	v161, v161__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v23, int32(3720), v161, v161__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3736, 1))) = uint8(v150)
	v166 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3740, 8))) = v166
	base.Simd_p_v128_store(m, v23, int32(3748), v161, v161__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3764, 1))) = uint8(v150)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3772, 8))) = v166
	v175 = int32(-1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3768, 4))) = v175
	base.Simd_p_v128_store(m, v23, int32(3780), v161, v161__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3796, 1))) = uint8(v150)
	base.Simd_p_v128_store(m, v23, int32(3800), v161, v161__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3813, 8))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3824, 4))) = v150
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3828, 1))) = uint8(v150)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3856, 4))) = v150
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3848, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3837, 8))) = v166
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3832, 8))) = v166
	v200 = v23 + int32(3864)
	base.MemoryFill(m, v200, v150, v155)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4084, 4))) = v157
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4080, 4))) = v159
	base.Simd_p_v128_store(m, v23, int32(4088), v161, v161__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4104, 1))) = uint8(v150)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4108, 8))) = v166
	base.Simd_p_v128_store(m, v23, int32(4116), v161, v161__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4132, 1))) = uint8(v150)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4140, 8))) = v166
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4136, 4))) = v175
	base.Simd_p_v128_store(m, v23, int32(4148), v161, v161__h)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4164, 1))) = uint8(v150)
	base.Simd_p_v128_store(m, v23, int32(4168), v161, v161__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4181, 8))) = v166
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v238 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 408, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 72, 8))) = v238
	v240 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 400, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 80, 8))) = v240
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 668, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 96, 4))) = v242
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 416, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 100, 4))) = v244
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 144, 4))) = v246
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 564, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 108, 4))) = v248
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 300, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 0, 4))) = v150
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 312, 4))) = v250
	v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 292, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 8))) = v254
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 556, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 148, 4))) = v256
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 560, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 156, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 244, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 160, 4))) = v260
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 248, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 176, 4))) = v262
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 752, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 169, 1))) = uint8(base.B2i32(v264 != v150))
	goto L2
L2:
	;
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 0, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 384, 4)))
	m.T0[v272].(func(*base.Module, int32, int32))(m, v268, v23+int32(3864))
	mBase = m.M
	v276 = m.ExcPending
	if v276 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v279 = v277 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 340, 4))) = v279
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 336, 4))) = v279
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	if v282 != 0 {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v282)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v284)), 120, 4)))
	m.T0[v285].(func(*base.Module, int32, int32))(m, v282, int32(0))
	mBase = m.M
	v287 = m.ExcPending
	if v287 != 0 {
		goto L3
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v290 = v288 + int32(312)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 340, 4))) = v290
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4))) = v290
	v293 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v293 != 0 {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	goto L7
L9:
	;
	v295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v293)), 0, 4)))
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v295)), 120, 4)))
	m.T0[v296].(func(*base.Module, int32, int32))(m, v293, int32(0))
	mBase = m.M
	v298 = m.ExcPending
	if v298 != 0 {
		goto L3
	} else {
		goto L12
	}
L10:
	;
	goto L11
L11:
	;
	v303 = F__Z25mysql_prepare_alter_tableP3THDP5TABLEP22Table_specification_stP10Alter_infoP15Alter_table_ctx(m, l0, l2, v23+int32(3496), v23+int32(3296), v120)
	mBase = m.M
	v304 = m.ExcPending
	if v304 != 0 {
		goto L3
	} else {
		goto L14
	}
L12:
	;
	goto L11
L13:
	;
	m.G0 = v23 + int32(4192)
	return v1145
L14:
	;
	if v303 != 0 {
		goto L15
	} else {
		goto L16
	}
L15:
	;
	v306 = int32(0)
	F_my_error(m, int32(1736), v306, v306)
	mBase = m.M
	v309 = m.ExcPending
	if v309 != 0 {
		goto L3
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 660, 4)))
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 312, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3636, 4))) = v312
	v314 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v314)), 1296, 4)))
	v319 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v315+l4<<(uint(int32(2))%32))), 0, 4)))
	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v319)), 0, 4)))
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v322)), 384, 4)))
	m.T0[v323].(func(*base.Module, int32, int32))(m, v319, v23+int32(3496))
	mBase = m.M
	v325 = m.ExcPending
	if v325 != 0 {
		goto L3
	} else {
		goto L19
	}
L18:
	;
	v1145 = int32(1)
	goto L13
L19:
	;
	v326 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3952, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3584, 8))) = v326
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 0, 4)))
	v330 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v329)), 112, 4)))
	v331 = m.T0[v330].(func(*base.Module, int32) int32)(m, v328)
	mBase = m.M
	v332 = m.ExcPending
	if v332 != 0 {
		goto L3
	} else {
		goto L20
	}
L20:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v335 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 112, 4)))
	v336 = m.T0[v335].(func(*base.Module, int32) int32)(m, v333)
	mBase = m.M
	v337 = m.ExcPending
	if v337 != 0 {
		goto L3
	} else {
		goto L21
	}
L21:
	;
	if v331 != v336 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 48, 4))) = int32(8730822)
	F_my_error(m, int32(1731), int32(0), v23+int32(48))
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L3
	} else {
		goto L25
	}
L23:
	;
	goto L24
L24:
	;
	v348 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v349 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 544, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3640, 4))) = v349
	v351 = int32(1)
	v353 = v23 + int32(3496)
	v354 = m.G0
	v356 = v354 - int32(224)
	m.G0 = v356
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v360 = v23 + int32(55)
	v361 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))) = uint8(v361)
	v366 = v23 + int32(3296)
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 20, 4)))
	v368 = F__ZN10Alter_infoC2ERKS_P11st_mem_root(m, v356+int32(16), v366, v367)
	mBase = m.M
	v369 = m.ExcPending
	if v369 != 0 {
		goto L3
	} else {
		goto L26
	}
L25:
	;
	v1145 = int32(1)
	goto L13
L26:
	;
	v370 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 12, 4))) = v370
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 4))) = v370
	v376 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v384 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 552, 4)))
	if v384 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	m.G0 = v356 + int32(224)
	if v386 != 0 {
		goto L144
	} else {
		goto L145
	}
L28:
	;
	v385 = int32(-2)
	goto L30
L29:
	;
	v385 = v370
	goto L30
L30:
	;
	v386 = F__ZL26mysql_prepare_create_tableP3THDP14HA_CREATE_INFOP10Alter_infoPjP7handlerPP6st_keyS5_i(m, v358, v353, v368, v356+int32(12), v376, v356+int32(8), v356+int32(216), v385)
	mBase = m.M
	v387 = m.ExcPending
	if v387 != 0 {
		goto L3
	} else {
		goto L31
	}
L31:
	;
	if v386 != 0 {
		goto L27
	} else {
		goto L32
	}
L32:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 588, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4)))
	v391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v390)), 0, 4)))
	if v391 != 0 {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	v400 = v390 + int32(4)
	v401 = v391
	v403 = v389
	goto L36
L34:
	;
	v430 = v389
	goto L35
L35:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v366)), 72, 4)))
	if v430 != v441 {
		goto L27
	} else {
		goto L39
	}
L36:
	;
	v414 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 89, 1))))
	v417 = v403 - base.B2i32(base.Ui32(int32(2)) < base.Ui32(v414))
	v418 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 0, 4)))
	if v418 != 0 {
		v400 = v400 + int32(4)
		v401 = v418
		v403 = v417
		goto L36
	} else {
		goto L38
	}
L37:
	;
	v430 = v417
	goto L35
L38:
	;
	goto L37
L39:
	;
	v444 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 727, 1))))
	if v444 != 0 {
		v453 = int32(1)
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v454 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 140, 4)))
	if v453 != v454 {
		goto L27
	} else {
		goto L43
	}
L41:
	;
	v445 = int32(0)
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 432, 4)))
	if v446 == v445 {
		v453 = v445
		goto L40
	} else {
		goto L42
	}
L42:
	;
	v451 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v446+int32(36))), 0, 4)))
	v453 = v451
	goto L40
L43:
	;
	v456 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 552, 4)))
	if v456 != 0 {
		goto L27
	} else {
		goto L44
	}
L44:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 544, 4)))
	v458 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 144, 4)))
	if v457 != v458 {
		goto L27
	} else {
		goto L45
	}
L45:
	;
	if v391 == int32(0) {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v603 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v604 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v603)), 0, 4)))
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v604)), 584, 4)))
	v606 = m.T0[v605].(func(*base.Module, int32, int32, int32) int32)(m, v603, v353, v592)
	mBase = m.M
	v607 = m.ExcPending
	if v607 != 0 {
		goto L3
	} else {
		goto L76
	}
L47:
	;
	v592 = int32(0)
	goto L46
L48:
	;
	goto L49
L49:
	;
	v474 = v390 + int32(4)
	v477 = int32(0)
	v479 = v391
	v481 = v368 - int32(-64)
	goto L50
L50:
	;
	v488 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 89, 1))))
	if base.Ui32(v488) <= base.Ui32(int32(1)) {
		goto L52
	} else {
		goto L53
	}
L51:
	;
	v592 = v576
	goto L46
L52:
	;
	v491 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 96, 4)))
	v492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v481)), 0, 4)))
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 4, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 68, 4)))
	if (v491^v494)&int32(1) != 0 {
		goto L27
	} else {
		goto L55
	}
L53:
	;
	v576 = v477
	v577 = v481
	goto L54
L54:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v474)), 0, 4)))
	if v580 != 0 {
		v474 = v474 + int32(4)
		v477 = v576
		v479 = v580
		v481 = v577
		goto L50
	} else {
		goto L75
	}
L55:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 124, 4)))
	if v498 != 0 {
		goto L56
	} else {
		goto L57
	}
L56:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 132, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 124, 4)))
	if v500 == int32(0) {
		goto L27
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 144, 4)))
	switch v529 - int32(2) {
	case 0, 4:
		goto L65
	default:
		goto L66
	}
L59:
	;
	v503 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 0, 4)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 0, 4)))
	if v503 != v504 {
		goto L27
	} else {
		goto L60
	}
L60:
	;
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 4, 4)))
	v507 = int32(1)
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 4, 4)))
	if base.B2i32(v506 == v507) != base.B2i32(v509 == v507) {
		goto L27
	} else {
		goto L61
	}
L61:
	;
	v513 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 223, 1))) = uint8(v513)
	v515 = int32(257)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 221, 2))) = uint16(v515)
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 12, 4)))
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v500)), 12, 4)))
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v517)), 0, 4)))
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v521)), 88, 4)))
	v523 = m.T0[v522].(func(*base.Module, int32, int32, int32) int32)(m, v517, v518, v356+int32(221))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L3
	} else {
		goto L62
	}
L62:
	;
	if v523 == int32(0) {
		goto L27
	} else {
		goto L63
	}
L63:
	;
	goto L58
L64:
	;
	v552 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 24, 8)))
	v554 = int64(32)
	v557 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 40, 8)))
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18485420, 0, 4)))
	v565 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v564)), 4, 4)))
	v566 = m.T0[v565].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18485312), base.I32_wrap_i64(v552), base.I32_wrap_i64(int64(base.Ui64(v552)>>(uint(v554)%64))), base.I32_wrap_i64(v557), base.I32_wrap_i64(int64(base.Ui64(v557)>>(uint(v554)%64))), int32(0))
	mBase = m.M
	v567 = m.ExcPending
	if v567 != 0 {
		goto L3
	} else {
		goto L71
	}
L65:
	;
	v546 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 96, 4))) = v546 | int32(1)
	goto L64
L66:
	;
	v532 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 68, 1))))
	if v532&int32(16) != 0 {
		goto L65
	} else {
		goto L67
	}
L67:
	;
	v535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v493)), 0, 4)))
	v536 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v535)), 0, 4)))
	v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v536)), 32, 4)))
	v538 = m.T0[v537].(func(*base.Module, int32) int32)(m, v535)
	mBase = m.M
	v539 = m.ExcPending
	if v539 != 0 {
		goto L3
	} else {
		goto L68
	}
L68:
	;
	if v538 != int32(15) {
		goto L64
	} else {
		goto L69
	}
L69:
	;
	v542 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v353)), 144, 4)))
	if v542 == int32(1) {
		goto L64
	} else {
		goto L70
	}
L70:
	;
	goto L65
L71:
	;
	if v566 != 0 {
		goto L27
	} else {
		goto L72
	}
L72:
	;
	v569 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v479)), 0, 4)))
	v570 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v569)), 484, 4)))
	v571 = m.T0[v570].(func(*base.Module, int32, int32) int32)(m, v479, v493)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L3
	} else {
		goto L73
	}
L73:
	;
	if v571 == int32(0) {
		goto L27
	} else {
		goto L74
	}
L74:
	;
	v576 = int32(1)
	v577 = v492
	goto L54
L75:
	;
	goto L51
L76:
	;
	if v606 != 0 {
		goto L27
	} else {
		goto L77
	}
L77:
	;
	v608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 216, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 644, 4)))
	if v610 != 0 {
		goto L79
	} else {
		goto L80
	}
L78:
	;
	v949 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))) = uint8(v949)
	goto L27
L79:
	;
	if v608 == int32(0) {
		goto L27
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	if v608 != 0 {
		goto L27
	} else {
		goto L143
	}
L82:
	;
	v613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 4)))
	v614 = int32(120)
	v616 = v613 + v608*v614
	v617 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 260, 4)))
	v620 = v617 + v610*v614
	v625 = v617
	goto L83
L83:
	;
	v641 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 60, 4)))
	if v641 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L84:
	;
	v856 = v613
	goto L122
L85:
	;
	v752 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 64, 4)))
	v753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 64, 4)))
	if v752 != v753 {
		goto L27
	} else {
		goto L109
	}
L86:
	;
	v650 = v613
	goto L89
L87:
	;
	goto L88
L88:
	;
	v678 = v613
	goto L93
L89:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v650+int32(60))), 0, 4)))
	if v666 == int32(0) {
		v738 = v650
		goto L85
	} else {
		goto L91
	}
L91:
	;
	v670 = v650 + int32(120)
	if base.Ui32(v670) < base.Ui32(v616) {
		v650 = v670
		goto L89
	} else {
		goto L92
	}
L92:
	;
	goto L27
L93:
	;
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(60))), 0, 4)))
	if v694 == v641 {
		goto L95
	} else {
		goto L96
	}
L94:
	;
	goto L27
L95:
	;
	v696 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 56, 4)))
	v699 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v678+int32(56))), 0, 4)))
	v700 = int32(0)
	if v641 == v700 {
		v724 = v700
		goto L99
	} else {
		goto L100
	}
L96:
	;
	goto L97
L97:
	;
	v730 = v678 + int32(120)
	if base.Ui32(v730) < base.Ui32(v616) {
		v678 = v730
		goto L93
	} else {
		goto L108
	}
L98:
	;
	if v724 == int32(0) {
		v738 = v678
		goto L85
	} else {
		goto L107
	}
L99:
	;
	goto L98
L100:
	;
	v705 = v696
	v706 = v699
	v707 = v641
	goto L101
L101:
	;
	v711 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 0, 1))))
	v712 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v706)), 0, 1))))
	if v711 == v712 {
		goto L103
	} else {
		goto L104
	}
L102:
	;
	v724 = v711 - v712
	goto L99
L103:
	;
	v714 = int32(1)
	v719 = v707 - v714
	if v719 != 0 {
		v705 = v705 + v714
		v706 = v706 + v714
		v707 = v719
		goto L101
	} else {
		goto L106
	}
L104:
	;
	goto L105
L105:
	;
	goto L102
L106:
	;
	v724 = v700
	goto L99
L107:
	;
	goto L97
L108:
	;
	goto L94
L109:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 0, 4)))
	v756 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 0, 4)))
	if (v755^v756)&int32(272401) != 0 {
		goto L27
	} else {
		goto L110
	}
L110:
	;
	v760 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 16, 4)))
	v761 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 16, 4)))
	if v760 != v761 {
		goto L27
	} else {
		goto L111
	}
L111:
	;
	if v760 != 0 {
		goto L112
	} else {
		goto L113
	}
L112:
	;
	v763 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v625)), 72, 4)))
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738)), 72, 4)))
	v775 = int32(0)
	goto L115
L113:
	;
	goto L114
L114:
	;
	v841 = v625 + int32(120)
	if base.Ui32(v841) < base.Ui32(v620) {
		v625 = v841
		goto L83
	} else {
		goto L121
	}
L115:
	;
	v789 = v775 + v763
	v790 = int32(12)
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789+v790)), 0, 4)))
	v793 = v775 + v767
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v790)), 0, 4)))
	if v792 != v796 {
		goto L27
	} else {
		goto L117
	}
L116:
	;
	goto L114
L117:
	;
	v798 = int32(22)
	v800 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v798)), 0, 2))))
	v803 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789+v798)), 0, 2))))
	if v800 != v803-int32(1) {
		goto L27
	} else {
		goto L118
	}
L118:
	;
	v807 = int32(24)
	v809 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v793+v807)), 0, 2))))
	v812 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v789+v807)), 0, 2))))
	if (v809^v812)&int32(128) != 0 {
		goto L27
	} else {
		goto L119
	}
L119:
	;
	v817 = v775 + int32(28)
	if base.Ui32(v763+v817) < base.Ui32(v763+v760*int32(28)) {
		v775 = v817
		goto L115
	} else {
		goto L120
	}
L120:
	;
	goto L116
L121:
	;
	goto L84
L122:
	;
	v863 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 60, 4)))
	v870 = v617
	goto L124
L123:
	;
	goto L78
L124:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+int32(60))), 0, 4)))
	if v863 == v886 {
		goto L127
	} else {
		goto L128
	}
L125:
	;
	v927 = v856 + int32(120)
	if base.Ui32(v927) < base.Ui32(v616) {
		v856 = v927
		goto L122
	} else {
		goto L142
	}
L126:
	;
	goto L125
L127:
	;
	if v863 == int32(0) {
		goto L126
	} else {
		goto L130
	}
L128:
	;
	goto L129
L129:
	;
	v924 = v870 + int32(120)
	if base.Ui32(v924) < base.Ui32(v620) {
		v870 = v924
		goto L124
	} else {
		goto L141
	}
L130:
	;
	v892 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v870+int32(56))), 0, 4)))
	v893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v856)), 56, 4)))
	v894 = int32(0)
	if v863 == v894 {
		v918 = v894
		goto L132
	} else {
		goto L133
	}
L131:
	;
	if v918 == int32(0) {
		goto L126
	} else {
		goto L140
	}
L132:
	;
	goto L131
L133:
	;
	v899 = v892
	v900 = v893
	v901 = v863
	goto L134
L134:
	;
	v905 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v899)), 0, 1))))
	v906 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v900)), 0, 1))))
	if v905 == v906 {
		goto L136
	} else {
		goto L137
	}
L135:
	;
	v918 = v905 - v906
	goto L132
L136:
	;
	v908 = int32(1)
	v913 = v901 - v908
	if v913 != 0 {
		v899 = v899 + v908
		v900 = v900 + v908
		v901 = v913
		goto L134
	} else {
		goto L139
	}
L137:
	;
	goto L138
L138:
	;
	goto L135
L139:
	;
	v918 = v894
	goto L132
L140:
	;
	goto L129
L141:
	;
	goto L27
L142:
	;
	goto L123
L143:
	;
	goto L78
L144:
	;
	v975 = int32(0)
	F_my_error(m, int32(1736), v975, v975)
	mBase = m.M
	v978 = m.ExcPending
	if v978 != 0 {
		goto L3
	} else {
		goto L147
	}
L145:
	;
	goto L146
L146:
	;
	v979 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 55, 1))))
	if v979 == int32(0) {
		goto L148
	} else {
		goto L149
	}
L147:
	;
	v1145 = v351
	goto L13
L148:
	;
	v983 = int32(0)
	F_my_error(m, int32(1736), v983, v983)
	mBase = m.M
	v986 = m.ExcPending
	if v986 != 0 {
		goto L3
	} else {
		goto L151
	}
L149:
	;
	goto L150
L150:
	;
	v987 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v988 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 668, 4)))
	v989 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v990 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 668, 4)))
	if v988 != v990 {
		goto L152
	} else {
		goto L153
	}
L151:
	;
	v1145 = v351
	goto L13
L152:
	;
	v993 = int32(0)
	F_my_error(m, int32(1736), v993, v993)
	mBase = m.M
	v996 = m.ExcPending
	if v996 != 0 {
		goto L3
	} else {
		goto L155
	}
L153:
	;
	goto L154
L154:
	;
	v997 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3964, 4)))
	v998 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3596, 4)))
	if v997 != v998 {
		goto L156
	} else {
		goto L157
	}
L155:
	;
	v1145 = v351
	goto L13
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 32, 4))) = int32(8764896)
	F_my_error(m, int32(1731), int32(0), v23+int32(32))
	mBase = m.M
	v1007 = m.ExcPending
	if v1007 != 0 {
		goto L3
	} else {
		goto L159
	}
L157:
	;
	goto L158
L158:
	;
	v1008 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3960, 4)))
	v1009 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 3592, 4)))
	if v1008 != v1009 {
		goto L160
	} else {
		goto L161
	}
L159:
	;
	v1145 = v351
	goto L13
L160:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4))) = int32(8750914)
	F_my_error(m, int32(1731), int32(0), v23+int32(16))
	mBase = m.M
	v1018 = m.ExcPending
	if v1018 != 0 {
		goto L3
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v1019 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v987)), 300, 4)))
	v1020 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v989)), 300, 4)))
	if v1019 != v1020 {
		goto L164
	} else {
		goto L165
	}
L163:
	;
	v1145 = v351
	goto L13
L164:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(8729626)
	F_my_error(m, int32(1731), int32(0), v23)
	mBase = m.M
	v1027 = m.ExcPending
	if v1027 != 0 {
		goto L3
	} else {
		goto L167
	}
L165:
	;
	goto L166
L166:
	;
	if l3 != 0 {
		goto L168
	} else {
		goto L169
	}
L167:
	;
	v1145 = v351
	goto L13
L168:
	;
	v1028 = m.G0
	v1030 = v1028 - int32(48)
	m.G0 = v1030
	v1032 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 8)))
	v1034 = v23 + int32(3864)
	v1035 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 72, 8)))
	v1036 = base.B2i32(v1032 == v1035)
	if v1032 == v1035 {
		goto L172
	} else {
		goto L173
	}
L169:
	;
	goto L170
L170:
	;
	v1145 = int32(0)
	goto L13
L171:
	;
	v1049 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 40, 8)))
	v1050 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1034)), 80, 8)))
	if v1049 != v1050 {
		goto L177
	} else {
		goto L178
	}
L172:
	;
	v1047 = v1030 + int32(16)
	v1048 = int32(1)
	goto L171
L173:
	;
	goto L174
L174:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 16, 4))) = int32(8731563)
	v1047 = v1030 + int32(16) | int32(4)
	v1048 = int32(2)
	goto L171
L175:
	;
	m.G0 = v1030 + int32(48)
	if v1112 != 0 {
		v1145 = v351
		goto L13
	} else {
		goto L185
	}
L176:
	;
	v1063 = v1058
	v1065 = v1030 + int32(16)
	goto L181
L177:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1047)), 0, 4))) = int32(8731617)
	v1058 = v1048
	goto L176
L178:
	;
	goto L179
L179:
	;
	if v1036 == int32(0) {
		v1058 = int32(1)
		goto L176
	} else {
		goto L180
	}
L180:
	;
	v1112 = int32(0)
	goto L175
L181:
	;
	v1081 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1065)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1030)), 0, 4))) = v1081
	F_my_error(m, int32(1731), int32(0), v1030)
	mBase = m.M
	v1086 = m.ExcPending
	if v1086 != 0 {
		goto L3
	} else {
		goto L183
	}
L182:
	;
	v1112 = int32(1)
	goto L175
L183:
	;
	v1090 = v1063 - int32(1)
	if v1090 != 0 {
		v1063 = v1090
		v1065 = v1065 + int32(4)
		goto L181
	} else {
		goto L184
	}
L184:
	;
	goto L182
L185:
	;
	goto L170
}
func F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	if l0 == int32(0) {
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v7 == int32(0) {
		} else {
			v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27589200, 0, 1))))
			if v11 == int32(0) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(0)
				v25 = v7
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(100))), 0, 4)))
				if v25 == int32(0) {
				} else {
					v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v40 == int32(0) {
					} else {
						v44 = F_malloc_usable_size(m, v25)
						mBase = m.M
						v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
					}
				}
				F_dlfree(m, v25)
				mBase = m.M
			} else {
				v16 = int32(27589048)
				v17 = F___pthread_mutex_lock(m, v16)
				mBase = m.M
				v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v19 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v19
				v22 = F___pthread_mutex_unlock(m, v16)
				mBase = m.M
				if v18 == v19 {
				} else {
					v25 = v18
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(100))), 0, 4)))
					if v25 == int32(0) {
					} else {
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v40 == int32(0) {
						} else {
							v44 = F_malloc_usable_size(m, v25)
							mBase = m.M
							v47 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v44))
						}
					}
					F_dlfree(m, v25)
					mBase = m.M
				}
			}
		}
	}
	return
}
func F__Z28initialize_encryption_pluginPv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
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
	var v54, v54__h uint64
	_, _ = v54, v54__h
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v64, v64__h uint64
	_, _ = v64, v64__h
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = int32(1)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4)))
	if v13 != 0 {
		v77 = v11
		m.G0 = v9 + int32(16)
		return v77
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459109, 0, 1))))
		if v15 == int32(0) {
			v19 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459109, 0, 1))) = uint8(v19)
			v23 = F_wolfSSL_OPENSSL_init_ssl(m, int64(0), int32(0))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459110, 0, 1))))
				if v28 == int32(0) {
					v32 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459110, 0, 1))) = uint8(v32)
				} else {
				}
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
				if v35 == int32(0) {
					v47 = int32(0)
					v49 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v47, l0)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
						v54, v54__h = base.Simd_p_v128_load(m, v52, int32(12))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
						if v56 != 0 {
							v58 = v56
						} else {
							v58 = int32(16406)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752104, 0, 4))) = v58
						v64, v64__h = base.Simd_p_fx690(m, 0x401800004017, 0x2b5800002b57, v54, v54__h, 0x0, 0x0)
						v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752084, 0, 4))) = v68
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = v49
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4))) = v73
						v77 = v47
						m.G0 = v9 + int32(16)
						return v77
					}
				} else {
					v38 = m.T0[v35].(func(*base.Module, int32) int32)(m, l0)
					mBase = m.M
					v39 = m.ExcPending
					if v39 != 0 {
						return int32(0)
					} else {
						if v38 == int32(0) {
							v47 = int32(0)
							v49 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v47, l0)
							mBase = m.M
							v50 = m.ExcPending
							if v50 != 0 {
								return int32(0)
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
								v54, v54__h = base.Simd_p_v128_load(m, v52, int32(12))
								v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
								if v56 != 0 {
									v58 = v56
								} else {
									v58 = int32(16406)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752104, 0, 4))) = v58
								v64, v64__h = base.Simd_p_fx690(m, 0x401800004017, 0x2b5800002b57, v54, v54__h, 0x0, 0x0)
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752084, 0, 4))) = v68
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = v49
								v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4))) = v73
								v77 = v47
								m.G0 = v9 + int32(16)
								return v77
							}
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v42
							F__Z15sql_print_errorPKcz(m, int32(8839399), v9)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return int32(0)
							} else {
								v77 = v11
								m.G0 = v9 + int32(16)
								return v77
							}
						}
					}
				}
			}
		} else {
			v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459110, 0, 1))))
			if v28 == int32(0) {
				v32 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27459110, 0, 1))) = uint8(v32)
			} else {
			}
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 24, 4)))
			if v35 == int32(0) {
				v47 = int32(0)
				v49 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v47, l0)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
					v54, v54__h = base.Simd_p_v128_load(m, v52, int32(12))
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
					if v56 != 0 {
						v58 = v56
					} else {
						v58 = int32(16406)
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752104, 0, 4))) = v58
					v64, v64__h = base.Simd_p_fx690(m, 0x401800004017, 0x2b5800002b57, v54, v54__h, 0x0, 0x0)
					v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752084, 0, 4))) = v68
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = v49
					v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4))) = v73
					v77 = v47
					m.G0 = v9 + int32(16)
					return v77
				}
			} else {
				v38 = m.T0[v35].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return int32(0)
				} else {
					if v38 == int32(0) {
						v47 = int32(0)
						v49 = F__Z11plugin_lockP3THDP13st_plugin_int(m, v47, l0)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 4, 4)))
							v54, v54__h = base.Simd_p_v128_load(m, v52, int32(12))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 28, 4)))
							if v56 != 0 {
								v58 = v56
							} else {
								v58 = int32(16406)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752104, 0, 4))) = v58
							v64, v64__h = base.Simd_p_fx690(m, 0x401800004017, 0x2b5800002b57, v54, v54__h, 0x0, 0x0)
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752084, 0, 4))) = v68
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752108, 0, 4))) = v49
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27752080, 0, 4))) = v73
							v77 = v47
							m.G0 = v9 + int32(16)
							return v77
						}
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v42
						F__Z15sql_print_errorPKcz(m, int32(8839399), v9)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return int32(0)
						} else {
							v77 = v11
							m.G0 = v9 + int32(16)
							return v77
						}
					}
				}
			}
		}
	}
}
func F__Z28json_compare_arrays_in_orderP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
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
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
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
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	v6 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v13 = F_json_scan_next(m, l0)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L5
	} else {
		goto L6
	}
L1:
	;
	return v113
L2:
	;
	v104 = F_json_skip_to_level(m, l0, v12)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L5
	} else {
		goto L45
	}
L3:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v89 = F_json_skip_to_level(m, l0, v88)
	mBase = m.M
	v90 = m.ExcPending
	if v90 != 0 {
		goto L5
	} else {
		goto L43
	}
L4:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v81 != int32(5) {
		v99 = v6
		goto L2
	} else {
		goto L42
	}
L5:
	;
	return int32(0)
L6:
	;
	if v13 != 0 {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	goto L8
L8:
	;
	v27 = F_json_scan_next(m, l1)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L5
	} else {
		goto L10
	}
L9:
	;
	goto L4
L10:
	;
	if v27 != 0 {
		goto L4
	} else {
		goto L11
	}
L11:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v29 != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	if v30 != 0 {
		goto L4
	} else {
		goto L13
	}
L13:
	;
	v31 = F_json_read_value(m, l0)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	if v31 != 0 {
		v113 = v6
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v33 = F_json_read_value(m, l1)
	mBase = m.M
	v34 = m.ExcPending
	if v34 != 0 {
		goto L5
	} else {
		goto L16
	}
L16:
	;
	if v33 != 0 {
		v113 = v6
		goto L1
	} else {
		goto L17
	}
L17:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v35 != v36 {
		v99 = v6
		goto L2
	} else {
		goto L18
	}
L18:
	;
	v38 = m.G1
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(372))), 0, 4)))
	goto L20
L19:
	;
	v67 = F_json_scan_next(m, l0)
	mBase = m.M
	v68 = m.ExcPending
	if v68 != 0 {
		goto L5
	} else {
		goto L40
	}
L20:
	;
	v43 = F__Z19check_stack_overrunP3THDlPh(m, v41, int32(16000))
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L21
	}
L21:
	;
	if v43 != 0 {
		goto L19
	} else {
		goto L22
	}
L22:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	switch v45 - int32(1) {
	case 0:
		goto L25
	case 1:
		goto L24
	default:
		goto L23
	}
L23:
	;
	v62 = F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_(m, l0, l1)
	mBase = m.M
	v63 = m.ExcPending
	if v63 != 0 {
		goto L5
	} else {
		goto L38
	}
L24:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	switch v55 - int32(1) {
	case 0:
		goto L3
	case 1:
		goto L33
	default:
		goto L32
	}
L25:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	if v48 != int32(1) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	if v48 != int32(2) {
		v99 = v6
		goto L2
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	v53 = F__Z21compare_nested_objectP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array(m, l0, l1, l3, l4)
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L5
	} else {
		goto L30
	}
L29:
	;
	goto L3
L30:
	;
	if v53 != 0 {
		goto L19
	} else {
		goto L31
	}
L31:
	;
	v99 = v6
	goto L2
L32:
	;
	v60 = F__ZL29json_find_overlap_with_scalarP16st_json_engine_tS0_(m, l1, l0)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L5
	} else {
		goto L36
	}
L33:
	;
	v58 = F__Z28json_compare_arrays_in_orderP16st_json_engine_tS0_P11st_mem_rootS0_P25st_mem_root_dynamic_array(m, l0, l1, l2, l3, l4)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L5
	} else {
		goto L34
	}
L34:
	;
	if v58 != 0 {
		goto L19
	} else {
		goto L35
	}
L35:
	;
	v99 = v6
	goto L2
L36:
	;
	if v60 != 0 {
		goto L19
	} else {
		goto L37
	}
L37:
	;
	v99 = v6
	goto L2
L38:
	;
	if v62 == int32(0) {
		v99 = v6
		goto L2
	} else {
		goto L39
	}
L39:
	;
	goto L19
L40:
	;
	if v67 == int32(0) {
		goto L8
	} else {
		goto L41
	}
L41:
	;
	goto L9
L42:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v99 = base.B2i32(v84 == int32(5))
	goto L2
L43:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4)))
	v92 = F_json_skip_to_level(m, l1, v91)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L5
	} else {
		goto L44
	}
L44:
	;
	v99 = v6
	goto L2
L45:
	;
	v106 = F_json_skip_to_level(m, l1, v11)
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L5
	} else {
		goto L46
	}
L46:
	;
	v113 = v99
	goto L1
}
func F__Z28pars_complete_graph_for_execPvP5trx_tP16mem_block_info_tP14row_prebuilt_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v6 = F__Z15que_fork_createP16mem_block_info_t(m, l2)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 40, 4))) = l1
		v11 = F__Z14que_thr_createP10que_fork_tP16mem_block_info_tP14row_prebuilt_t(m, v6, l2, l3)
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 36, 4))) = l0
			if l0 != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v11
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1508, 4))) = int32(0)
			return v11
		}
	}
}
func F__Z28write_bin_log_with_if_existsP3THDbbbb(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8)))
	if l2 != 0 {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v6 | int64(268435456)
	} else {
	}
	if l3 == int32(0) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
		v15 = F__Z13write_bin_logP3THDbPKcmb(m, l0, l1, v12, v13, int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v6
			return v15
		}
	} else {
		F__ZN3THD26set_binlog_flags_for_alterEh(m, l0, int32(4))
		mBase = m.M
		v23 = m.ExcPending
		if v23 != 0 {
			return int32(0)
		} else {
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v27 = F__Z13write_bin_logP3THDbPKcmb(m, l0, l1, v24, v25, int32(0))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				F__ZN3THD26set_binlog_flags_for_alterEh(m, l0, int32(0))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					F__ZN3THD29set_binlog_start_alter_seq_noEy(m, l0)
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1904, 8))) = v6
						return v27
					}
				}
			}
		}
	}
}
