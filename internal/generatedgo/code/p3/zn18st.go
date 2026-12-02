package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN18st_select_lex_unit19add_fake_select_lexEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v26, v26__h uint64
	_, _ = v26, v26__h
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v51 int32
	_ = v51
	var v198 int32
	_ = v198
	var v221 int32
	_ = v221
	var v225 int32
	_ = v225
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236, v236__h uint64
	_, _ = v236, v236__h
	var v240 int64
	_ = v240
	var v248 int32
	_ = v248
	var v264 int32
	_ = v264
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v316 int32
	_ = v316
	var v382 int32
	_ = v382
	var v385 int32
	_ = v385
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v410 int32
	_ = v410
	var v416 int64
	_ = v416
	var v426 int32
	_ = v426
	var v437 int32
	_ = v437
	var v443 int32
	_ = v443
	var v464, v464__h uint64
	_, _ = v464, v464__h
	var v499 int32
	_ = v499
	var v502 int32
	_ = v502
	var v503 int32
	_ = v503
	var v505 int32
	_ = v505
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v513 int32
	_ = v513
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v518 int32
	_ = v518
	var v519 int32
	_ = v519
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v525 int32
	_ = v525
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v535 int32
	_ = v535
	var v537 int32
	_ = v537
	var v538 int32
	_ = v538
	var v544 int32
	_ = v544
	v6 = m.G0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v10 = F_alloc_root(m, v8, int32(712))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		m.ExcPending = 0
		m.G0 = v6
		F__ZSt9terminatev(m)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		if v10 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4))) = int32(0)
			return int32(1)
		} else {
			v26, v26__h = 0x0, 0x0
			v27 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v27
			v30 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = v30
			base.Simd_p_v128_store(m, v10, v27, v26, v26__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 44, 8))) = v30
			base.Simd_p_v128_store(m, v10, int32(52), v26, v26__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 180, 4))) = v27
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 8))) = v30
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 76, 1))) = uint8(v27)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 4))) = int32(4229)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 192, 4))) = v27
			v51 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 172, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 216, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 184, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 208, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 228, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 176, 4))) = v10 + int32(172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 188, 4))) = v10 + int32(184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 212, 4))) = v10 + int32(208)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 240, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 224, 4))) = v10 + int32(220)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 220, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 232, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 236, 4))) = v10 + int32(232)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 252, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 244, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 248, 4))) = v10 + int32(244)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 264, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 256, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 260, 4))) = v10 + int32(256)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 276, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 268, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 272, 4))) = v10 + int32(268)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 288, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 300, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 284, 4))) = v10 + int32(280)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 280, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 312, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 296, 4))) = v10 + int32(292)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 292, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 304, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 308, 4))) = v10 + int32(304)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 328, 4))) = v10 + int32(324)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 340, 4))) = v10 + int32(336)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 352, 4))) = v10 + int32(348)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 356, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 368, 4))) = v27
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 320, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 344, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 380, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 364, 4))) = v10 + int32(360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 360, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 372, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 376, 4))) = v10 + int32(372)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 392, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 452, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 428, 4))) = v10 + int32(424)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 420, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 416, 4))) = v10 + int32(412)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 408, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 404, 4))) = v10 + int32(400)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 396, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 388, 4))) = v10 + int32(384)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 384, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 464, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 448, 4))) = v10 + int32(444)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 444, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 484, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 460, 4))) = v10 + int32(456)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 456, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 480, 4))) = v10 + int32(476)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 476, 4))) = v51
			v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 688, 4))) = v27
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 596, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 500, 8))) = v30
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 496, 4))) = v198 & int32(-97)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 704, 4))) = v27
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 684, 4))) = v10 + int32(680)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 680, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 700, 4))) = v10 + int32(696)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 696, 4))) = v51
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4))) = v10
			v221 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l0
			v225 = l0 + int32(1432)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v225
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v221
			v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v230 = int32(-1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 588, 4))) = v230
			v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v232)), 96, 4))) = v233
			v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v236, v236__h = 0x0, 0x0
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 24, 4))) = v221
			v240 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 32, 8))) = v240
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 320, 8))) = v240
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 40, 1))) = uint8(v221)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 240, 4))) = v221
			v248 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 232, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 312, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 304, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 288, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 368, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 280, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 328, 4))) = v235 + int32(324)
			v264 = v235 + int32(232)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 236, 4))) = v264
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 160, 4))) = v264
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 308, 4))) = v235 + int32(304)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 284, 4))) = v235 + int32(280)
			v273 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 41, 1))))
			v275 = v273 & int32(252)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 41, 1))) = uint8(v275)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 392, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 364, 4))) = v235 + int32(360)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 360, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 384, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 388, 4))) = v235 + int32(384)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 228, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 220, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 224, 4))) = v235 + int32(220)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 612, 4))) = v230
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 436, 8))) = v240
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 432, 2))) = uint16(v221)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 192, 4))) = v221
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 120, 8))) = v240
			base.Simd_p_v128_store(m, v235, int32(104), v236, v236__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 184, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 188, 4))) = v235 + int32(184)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 576, 4))) = v221
			v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 496, 4))) = v316&int32(-33554432) | int32(57344)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 76, 1))) = uint8(v221)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 68, 4))) = int32(4229)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 80, 4))) = v221
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 630, 1))) = uint8(v221)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 552, 4))) = v221
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 52, 8))) = v240
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 500, 8))) = v240
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 608, 4))) = v221
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 621, 8))) = v240
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 16, 4))) = v221
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 616, 8))) = v240
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 648, 1))) = uint8(v221)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 688, 4))) = v221
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 632, 8))) = v240
			base.Simd_p_v128_store(m, v235, int32(528), v236, v236__h)
			base.Simd_p_v128_store(m, v235, int32(512), v236, v236__h)
			base.Simd_p_v128_store(m, v235, int32(560), v236, v236__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 64, 4))) = v235
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 704, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 684, 4))) = v235 + int32(680)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 680, 4))) = v248
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 700, 4))) = v235 + int32(696)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 696, 4))) = v248
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 692, 1))) = uint8(v221)
			base.Simd_p_v128_store(m, v235, int32(592), v236, v236__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 644, 4))) = v221
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 472, 4))) = v221
			base.Simd_p_v128_store(m, v235, int32(144), v236, v236__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 640, 4))) = v221
			v382 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 264, 4))) = v382
			v385 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 244, 4))) = v385
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 252, 4))) = v382
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 332, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 256, 4))) = v385
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 248, 4))) = v235 + int32(244)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 340, 4))) = v235 + int32(336)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 260, 4))) = v235 + int32(256)
			v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 356, 4)))
			if v402 == v382 {
			} else {
				v405 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4)))
				if v405 == int32(0) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 8, 4))) = int32(0)
				}
			}
			v410 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 592, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 508, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 108, 4))) = v410
			v416 = int64(0)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 88, 8))) = v416
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 168, 4))) = v410
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 580, 8))) = v416
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 216, 4))) = v410
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 32, 8))) = v416
			v426 = int32(18584248)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 208, 4))) = v426
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 436, 8))) = v416
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 432, 2))) = uint16(v410)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 396, 8))) = v416
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 136, 4))) = v410
			v437 = v235 + int32(208)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 212, 4))) = v437
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 404, 4))) = v235 + int32(400)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 204, 4))) = v437
			v443 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 496, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 496, 4))) = v443 & int32(-16259085)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 612, 4))) = int32(-1)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 196, 8))) = v416
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 180, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 172, 4))) = v426
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 176, 4))) = v235 + int32(172)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 556, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 164, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 144, 4))) = v410
			v464, v464__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v235, int32(656), v464, v464__h)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 676, 4))) = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 476, 4))) = v426
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 480, 4))) = v235 + int32(476)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 484, 8))) = v416
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 152, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 276, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 604, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 544, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 272, 4))) = v235 + int32(268)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 268, 4))) = v426
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 629, 1))) = uint8(v410)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 548, 1))) = uint8(v410)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 472, 4))) = v410
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 492, 4))) = int32(2)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 640, 8))) = v416
			v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 24, 4))) = int32(4)
			v502 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v503 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 41, 1))))
			v505 = v503 | int32(2)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v502)), 41, 1))) = uint8(v505)
			v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v507)), 44, 4))) = v508
			v510 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v511 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v510)), 76, 1))) = uint8(v511)
			v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 64, 4))) = v513
			v515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v515)), 132, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 132, 4))) = v516
			v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1432, 4)))
			v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
			v520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v519)), 608, 4)))
			v521 = F__ZN13st_select_lex14set_nest_levelEi(m, v518, v520)
			mBase = m.M
			v522 = m.ExcPending
			if v522 != 0 {
				return int32(0)
			} else {
				if v521 != 0 {
					v544 = int32(1)
				} else {
					v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
					v525 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 0, 4)))
					if v525 != 0 {
						v526 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v525)), 24, 4)))
						if base.Ui32(int32(3)) <= base.Ui32(v526-int32(1)) {
							v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
							v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 41, 1))))
							v535 = v533 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 41, 1))) = uint8(v535)
							v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 2320, 4))) = v538
						} else {
						}
					} else {
						v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 152, 4)))
						if v531 != 0 {
						} else {
							v532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
							v533 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 41, 1))))
							v535 = v533 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532)), 41, 1))) = uint8(v535)
							v537 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
							v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v225)), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v537)), 2320, 4))) = v538
						}
					}
					v544 = int32(0)
				}
				return v544
			}
		}
	}
}
func F__ZN18st_select_lex_unit21join_union_item_typesEP3THDR4ListI4ItemEj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v47 int32
	_ = v47
	var v59 int32
	_ = v59
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v95 int32
	_ = v95
	var v106 int32
	_ = v106
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v231 int32
	_ = v231
	var v232 int32
	_ = v232
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v306 int32
	_ = v306
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v318 int32
	_ = v318
	var v339 int32
	_ = v339
	var v348 int32
	_ = v348
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v373 int32
	_ = v373
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v381 int32
	_ = v381
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v417 int32
	_ = v417
	var v419 int32
	_ = v419
	var v421 int32
	_ = v421
	var v441 int32
	_ = v441
	var v453 int32
	_ = v453
	var v466 int32
	_ = v466
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v472 int32
	_ = v472
	var v473 int32
	_ = v473
	var v474 int32
	_ = v474
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v486 int32
	_ = v486
	var v498 int32
	_ = v498
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v502 int32
	_ = v502
	var v504 int32
	_ = v504
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v510 int32
	_ = v510
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v523 int32
	_ = v523
	var v526 int32
	_ = v526
	var v531 int32
	_ = v531
	var v541 int32
	_ = v541
	var v542 int32
	_ = v542
	var v562 int32
	_ = v562
	var v564 int32
	_ = v564
	var v571 int32
	_ = v571
	var v576 int32
	_ = v576
	var v577 int32
	_ = v577
	var v578 int32
	_ = v578
	var v580 int32
	_ = v580
	var v585 int32
	_ = v585
	var v605 int32
	_ = v605
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v624 int32
	_ = v624
	var v655 int32
	_ = v655
	var v657 int32
	_ = v657
	var v658 int32
	_ = v658
	var v659 int32
	_ = v659
	var v665 int32
	_ = v665
	var v666 int32
	_ = v666
	var v675 int32
	_ = v675
	var v677 int32
	_ = v677
	var v681 int32
	_ = v681
	var v688 int32
	_ = v688
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v695 int32
	_ = v695
	var v697 int32
	_ = v697
	var v698 int32
	_ = v698
	var v704 int32
	_ = v704
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v718 int32
	_ = v718
	var v719 int64
	_ = v719
	var v722 int32
	_ = v722
	var v723 int32
	_ = v723
	var v725 int64
	_ = v725
	var v729 int64
	_ = v729
	var v732 int32
	_ = v732
	var v734, v734__h uint64
	_, _ = v734, v734__h
	var v737 int32
	_ = v737
	var v739 int32
	_ = v739
	var v744 int32
	_ = v744
	var v746 int32
	_ = v746
	var v751 int32
	_ = v751
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v762 int32
	_ = v762
	var v768 int32
	_ = v768
	var v771 int32
	_ = v771
	var v777 int32
	_ = v777
	var v779 int32
	_ = v779
	var v780 int32
	_ = v780
	var v782 int32
	_ = v782
	var v788 int32
	_ = v788
	var v789 int32
	_ = v789
	var v809 int32
	_ = v809
	var v810 int32
	_ = v810
	var v811 int32
	_ = v811
	var v812 int32
	_ = v812
	var v820 int32
	_ = v820
	var v826 int32
	_ = v826
	v5 = int32(0)
	v20 = m.G0
	v22 = v20 - int32(32)
	m.G0 = v22
	goto L1
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 368, 4)))
	v30 = base.I64_extend_i32_u(v27) * int64(56)
	v31 = base.I32_wrap_i64(v30)
	if base.I32_wrap_i64(int64(base.Ui64(v30)>>(uint(int64(32))%64))) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	if v38 == int32(0) {
		v826 = int32(1)
		goto L10
	} else {
		goto L11
	}
L3:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L8
	} else {
		goto L9
	}
L4:
	;
	v37 = int32(-1)
	goto L6
L5:
	;
	v37 = v31 | int32(4)
	goto L6
L6:
	;
	v38 = F_alloc_root(m, v24, v37)
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L3
	} else {
		goto L7
	}
L7:
	;
	goto L2
L8:
	;
	return int32(0)
L9:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L10:
	;
	m.G0 = v22 + int32(32)
	return v826 & int32(1)
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 0, 4))) = v27
	if v27 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v59 = int32(0)
	goto L15
L13:
	;
	goto L14
L14:
	;
	if l3 != 0 {
		goto L23
	} else {
		goto L24
	}
L15:
	;
	v72 = v59 + v38
	v75 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(40))), 0, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(28))), 0, 4))) = v75
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(44))), 0, 4))) = int32(18767672)
	goto L17
L16:
	;
	goto L14
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(20))), 0, 4))) = int32(6)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(16))), 0, 4))) = int32(18519724)
	v95 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(14))), 0, 1))) = uint8(v95)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(12))), 0, 2))) = uint16(v95)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(8))), 0, 4))) = v95
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18519736, 0, 4)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(48))), 0, 8))) = int64(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(56))), 0, 1))) = uint8(v95)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(4))), 0, 4))) = int32(16841380)
	if v106&int32(4096) != 0 {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v125 = int32(223)
	goto L20
L19:
	;
	v125 = int32(255)
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72+int32(24))), 0, 4))) = v125
	v128 = v59 + int32(56)
	if v31 != v128 {
		v59 = v128
		goto L15
	} else {
		goto L21
	}
L21:
	;
	goto L16
L22:
	;
	v810 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 0, 4)))
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v810)), 4, 4)))
	v812 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 8, 4))) = int32(8754328)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4))) = v812
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4))) = v811
	F_my_error(m, int32(4078), int32(0), v22)
	mBase = m.M
	v820 = m.ExcPending
	if v820 != 0 {
		goto L8
	} else {
		goto L124
	}
L23:
	;
	v150 = v38 + int32(44)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v160 = v151
	v164 = v5
	goto L26
L24:
	;
	goto L25
L25:
	;
	v277 = v38 + int32(4)
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 368, 4)))
	if v280 != 0 {
		goto L46
	} else {
		goto L47
	}
L26:
	;
	v171 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 360, 4)))
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 4, 4)))
	if v172 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	goto L25
L28:
	;
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 4)))
	v254 = v164 + int32(1)
	if v254 != l3 {
		v160 = v252
		v164 = v254
		goto L26
	} else {
		goto L43
	}
L29:
	;
	if v160 != v151 {
		goto L30
	} else {
		goto L31
	}
L30:
	;
	v180 = v172
	v181 = v150
	v182 = v171
	goto L33
L31:
	;
	goto L32
L32:
	;
	v209 = v172
	v210 = v150
	v211 = v171
	goto L39
L33:
	;
	v195 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 0, 4)))
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 100, 4)))
	v197 = m.T0[v196].(func(*base.Module, int32) int32)(m, v180)
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L8
	} else {
		goto L35
	}
L34:
	;
	goto L28
L35:
	;
	v199 = F__ZN30Type_handler_hybrid_field_type20aggregate_for_resultEPK12Type_handler(m, v181, v197)
	mBase = m.M
	v200 = m.ExcPending
	if v200 != 0 {
		goto L8
	} else {
		goto L36
	}
L36:
	;
	if v199 != 0 {
		goto L22
	} else {
		goto L37
	}
L37:
	;
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 4)))
	v204 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v203)), 4, 4)))
	if v204 != 0 {
		v180 = v204
		v181 = v181 + int32(56)
		v182 = v203
		goto L33
	} else {
		goto L38
	}
L38:
	;
	goto L34
L39:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209)), 0, 4)))
	v225 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 100, 4)))
	v226 = m.T0[v225].(func(*base.Module, int32) int32)(m, v209)
	mBase = m.M
	v227 = m.ExcPending
	if v227 != 0 {
		goto L8
	} else {
		goto L41
	}
L40:
	;
	goto L28
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 0, 4))) = v226
	v231 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v211)), 0, 4)))
	v232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v231)), 4, 4)))
	if v232 != 0 {
		v209 = v232
		v210 = v210 + int32(56)
		v211 = v231
		goto L39
	} else {
		goto L42
	}
L42:
	;
	goto L40
L43:
	;
	goto L27
L44:
	;
	if v655 != 0 {
		v826 = int32(1)
		goto L10
	} else {
		goto L88
	}
L45:
	;
	v655 = v624
	goto L44
L46:
	;
	v286 = v277 - int32(32)
	v288 = int32(0)
	goto L49
L47:
	;
	v318 = v5
	goto L48
L48:
	;
	if l3 != 0 {
		goto L54
	} else {
		goto L55
	}
L49:
	;
	v304 = v286 + int32(56)
	v305 = F__ZN9Item_args15alloc_argumentsEP3THDj(m, v304, l1, l3)
	mBase = m.M
	v306 = m.ExcPending
	if v306 != 0 {
		goto L8
	} else {
		goto L51
	}
L50:
	;
	v318 = v309
	goto L48
L51:
	;
	if v305 != 0 {
		v624 = int32(1)
		goto L45
	} else {
		goto L52
	}
L52:
	;
	v308 = v288 + int32(1)
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 368, 4)))
	if base.Ui32(v308) < base.Ui32(v309) {
		v286 = v304
		v288 = v308
		goto L49
	} else {
		goto L53
	}
L53:
	;
	goto L50
L54:
	;
	v339 = v279
	v348 = v5
	goto L57
L55:
	;
	v441 = v318
	goto L56
L56:
	;
	if v441 == int32(0) {
		v655 = int32(0)
		goto L44
	} else {
		goto L70
	}
L57:
	;
	v352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 360, 4)))
	v353 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v352)), 4, 4)))
	if v353 != 0 {
		goto L59
	} else {
		goto L60
	}
L58:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 368, 4)))
	v441 = v421
	goto L56
L59:
	;
	v357 = v38 + int32(40)
	v359 = v353
	v361 = v352
	goto L62
L60:
	;
	goto L61
L61:
	;
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v339)), 0, 4)))
	v419 = v348 + int32(1)
	if v419 != l3 {
		v339 = v417
		v348 = v419
		goto L57
	} else {
		goto L69
	}
L62:
	;
	v373 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 68, 1))))
	if v373&int32(4) == int32(0) {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	goto L61
L64:
	;
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 396, 4)))
	v380 = m.T0[v379].(func(*base.Module, int32) int32)(m, v359)
	mBase = m.M
	v381 = m.ExcPending
	if v381 != 0 {
		goto L8
	} else {
		goto L67
	}
L65:
	;
	v382 = v359
	goto L66
L66:
	;
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4))) = v383 + int32(1)
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357-int32(12))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389+v383<<(uint(int32(2))%32))), 0, 4))) = v382
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 0, 4)))
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396)), 4, 4)))
	if v397 != 0 {
		v357 = v357 + int32(56)
		v359 = v397
		v361 = v396
		goto L62
	} else {
		goto L68
	}
L67:
	;
	v382 = v380
	goto L66
L68:
	;
	goto L63
L69:
	;
	goto L58
L70:
	;
	v453 = int32(0)
	goto L71
L71:
	;
	v466 = v277 + v453*int32(56)
	v467 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 24, 4)))
	v468 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 36, 4)))
	if v468 == int32(0) {
		goto L73
	} else {
		goto L74
	}
L72:
	;
	v624 = v611
	goto L45
L73:
	;
	v605 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 40, 4)))
	v609 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v605)), 0, 4)))
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 568, 4)))
	v611 = m.T0[v610].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, v605, l1, int32(18629360), v466+int32(40), v466, v467, v468)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L8
	} else {
		goto L85
	}
L74:
	;
	v472 = v468 & int32(3)
	v473 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 52, 1))))
	v474 = int32(0)
	if base.Ui32(int32(4)) <= base.Ui32(v468) {
		goto L75
	} else {
		goto L76
	}
L75:
	;
	v484 = v467
	v485 = v474
	v486 = v473
	goto L78
L76:
	;
	v541 = v474
	v542 = v473
	goto L77
L77:
	;
	v562 = v467 + v541<<(uint(int32(2))%32)
	v564 = v542
	v571 = v472
	goto L82
L78:
	;
	v498 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484)), 0, 4)))
	v499 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v498)), 68, 1))))
	v500 = int32(1)
	v502 = v499&v500 | v486
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 52, 1))) = uint8(v502)
	v504 = int32(4)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+v504)), 0, 4)))
	v507 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 68, 1))))
	v510 = v507&v500 | v502
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 52, 1))) = uint8(v510)
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(8))), 0, 4)))
	v515 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v514)), 68, 1))))
	v518 = v515&v500 | v510
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 52, 1))) = uint8(v518)
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v484+int32(12))), 0, 4)))
	v523 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v522)), 68, 1))))
	v526 = v523&v500 | v518
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 52, 1))) = uint8(v526)
	v531 = v485 + v504
	if v468&int32(-4) != v531 {
		v484 = v484 + int32(16)
		v485 = v531
		v486 = v526
		goto L78
	} else {
		goto L80
	}
L79:
	;
	if v472 == int32(0) {
		goto L73
	} else {
		goto L81
	}
L80:
	;
	goto L79
L81:
	;
	v541 = v531
	v542 = v526
	goto L77
L82:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v562)), 0, 4)))
	v577 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576)), 68, 1))))
	v578 = int32(1)
	v580 = v577&v578 | v564
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v466)), 52, 1))) = uint8(v580)
	v585 = v571 - v578
	if v585 != 0 {
		v562 = v562 + int32(4)
		v564 = v580
		v571 = v585
		goto L82
	} else {
		goto L84
	}
L83:
	;
	goto L73
L84:
	;
	goto L83
L85:
	;
	if v611 != 0 {
		v624 = v611
		goto L45
	} else {
		goto L86
	}
L86:
	;
	v614 = v453 + int32(1)
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 368, 4)))
	if base.Ui32(v614) < base.Ui32(v615) {
		v453 = v614
		goto L71
	} else {
		goto L87
	}
L87:
	;
	goto L72
L88:
	;
	v657 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1420, 4)))
	if v657 != 0 {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v658 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v657)), 128, 1))))
	v659 = v658
	goto L91
L90:
	;
	v659 = int32(0)
	goto L91
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(18584248)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l2
	v665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 360, 4)))
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665)), 4, 4)))
	if v666 != 0 {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	v675 = v38 + int32(56)
	v677 = v666
	v681 = v665
	goto L95
L93:
	;
	goto L94
L94:
	;
	v809 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10448, 1))))
	v826 = v809
	goto L10
L95:
	;
	v688 = int32(1)
	if v659&v688 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L96:
	;
	goto L94
L97:
	;
	v693 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675)), 0, 1))))
	v694 = v693
	goto L99
L98:
	;
	v694 = v688
	goto L99
L99:
	;
	goto L100
L100:
	;
	v695 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v697 = F_alloc_root(m, v695, int32(92))
	mBase = m.M
	v698 = m.ExcPending
	if v698 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	if v697 != 0 {
		goto L105
	} else {
		goto L106
	}
L102:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v704 = m.ExcPending
	if v704 != 0 {
		goto L8
	} else {
		goto L104
	}
L103:
	;
	goto L101
L104:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L105:
	;
	v707 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v675-int32(12))), 0, 4)))
	v708 = F__ZN4ItemC2EP3THD(m, v697, l1)
	mBase = m.M
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 80, 4))) = v707
	goto L108
L106:
	;
	goto L107
L107:
	;
	goto L113
L108:
	;
	v713 = v675 - int32(52)
	v714 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713)), 0, 4)))
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 24, 4)))
	m.T0[v715].(func(*base.Module, int32, int32))(m, v22+int32(24), v713)
	mBase = m.M
	v717 = m.ExcPending
	if v717 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	v725 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 24, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 84, 8))) = v725
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 0, 4))) = int32(16313160)
	v729 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 52, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 52, 8))) = v729
	v732 = v675 - int32(48)
	base.Simd_p_fx121(m, v732, v708)
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v732)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 20, 4))) = v737
	v739 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 68, 2))))
	v744 = v739&int32(-2) | v694&int32(1)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 68, 2))) = uint16(v744)
	v746 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v677)), 68, 2))))
	v751 = v746&int32(24) | v744&int32(65511)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v708)), 68, 2))) = uint16(v751)
	goto L107
L110:
	;
	v718 = int32(m.ExcTag)
	v719 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v22
	v722 = F__ZN16Item_basic_valueD2Ev(m, v708)
	mBase = m.M
	v723 = m.ExcPending
	if v723 != 0 {
		goto L8
	} else {
		goto L112
	}
L111:
	;
	goto L109
L112:
	;
	{
		m.ExcTag = uint32(v718)
		m.ExcVals[0] = uint64(v719)
		m.ExcPending = 1
	}
	goto L8
L113:
	;
	v756 = m.G1
	v759 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v756+int32(372))), 0, 4)))
	goto L116
L114:
	;
	if v761 == int32(0) {
		goto L120
	} else {
		goto L121
	}
L115:
	;
	m.ExcPending = 0
	m.G0 = v22
	F__ZSt9terminatev(m)
	mBase = m.M
	v768 = m.ExcPending
	if v768 != 0 {
		goto L8
	} else {
		goto L118
	}
L116:
	;
	v761 = F_thd_alloc(m, v759, int32(8))
	mBase = m.M
	v762 = m.ExcPending
	if v762 != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	goto L114
L118:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L119:
	;
	v788 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v681)), 0, 4)))
	v789 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v788)), 4, 4)))
	if v789 != 0 {
		v675 = v675 + int32(56)
		v677 = v789
		v681 = v788
		goto L95
	} else {
		goto L123
	}
L120:
	;
	v771 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v771)), 0, 4))) = int32(0)
	goto L119
L121:
	;
	goto L122
L122:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 4, 4))) = v697
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v761)), 0, 4))) = int32(18584248)
	v777 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v777)), 0, 4))) = v761
	v779 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v780 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v779)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v780
	v782 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v782 + int32(1)
	goto L119
L123:
	;
	goto L96
L124:
	;
	v826 = int32(1)
	goto L10
}
func F__ZN18st_select_lex_unit22cleanup_stranded_unitsEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = int32(0)
	if v3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v7 = v3
	goto L4
L2:
	;
	goto L3
L3:
	;
	return
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 44, 4))) = int32(0)
	v11 = F__ZN18st_select_lex_unit7cleanupEv(m, v7)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return
L7:
	;
	if v8 != 0 {
		v7 = v8
		goto L4
	} else {
		goto L8
	}
L8:
	;
	goto L5
}
func F__ZN18st_select_lex_unit9set_limitEP13st_select_lex(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int64
	_ = v24
	var v25 int32
	_ = v25
	var v26 int64
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int64
	_ = v46
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v54 int64
	_ = v54
	var v57 int64
	_ = v57
	var v59 int64
	_ = v59
	v6 = int64(-1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 436, 4)))
	if v7 == int32(0) {
		v26 = v6
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 4)))
		if v27 == int32(0) {
			v48 = int64(0)
			v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
			v51 = int64(0)
			if v26 == v51 {
				v54 = v51
			} else {
				v54 = v48
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
			v57 = v54 + v26
			if base.Ui64(v57) < base.Ui64(v26) {
				v59 = int64(-1)
			} else {
				v59 = v57
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
			return
		} else {
			v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 1))))
			if v30&int32(4) == int32(0) {
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1428, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4)))
				v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v27, v37, int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return
				} else {
					if v41 != 0 {
						v48 = int64(-1)
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
						v51 = int64(0)
						if v26 == v51 {
							v54 = v51
						} else {
							v54 = v48
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
						v57 = v54 + v26
						if base.Ui64(v57) < base.Ui64(v26) {
							v59 = int64(-1)
						} else {
							v59 = v57
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
						return
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
						v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							v48 = v46
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
							v51 = int64(0)
							if v26 == v51 {
								v54 = v51
							} else {
								v54 = v48
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
							v57 = v54 + v26
							if base.Ui64(v57) < base.Ui64(v26) {
								v59 = int64(-1)
							} else {
								v59 = v57
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
							return
						}
					}
				}
			} else {
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
				v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return
				} else {
					v48 = v46
					v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
					v51 = int64(0)
					if v26 == v51 {
						v54 = v51
					} else {
						v54 = v48
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
					v57 = v54 + v26
					if base.Ui64(v57) < base.Ui64(v26) {
						v59 = int64(-1)
					} else {
						v59 = v57
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
					return
				}
			}
		}
	} else {
		v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 68, 1))))
		if v10&int32(4) == int32(0) {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 1428, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 44, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32, int32, int32) int32)(m, v7, v16, int32(0))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				if v20 != 0 {
					v26 = v6
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 4)))
					if v27 == int32(0) {
						v48 = int64(0)
						v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
						v51 = int64(0)
						if v26 == v51 {
							v54 = v51
						} else {
							v54 = v48
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
						v57 = v54 + v26
						if base.Ui64(v57) < base.Ui64(v26) {
							v59 = int64(-1)
						} else {
							v59 = v57
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
						return
					} else {
						v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 1))))
						if v30&int32(4) == int32(0) {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
							v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1428, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4)))
							v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v27, v37, int32(0))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return
							} else {
								if v41 != 0 {
									v48 = int64(-1)
									v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
									v51 = int64(0)
									if v26 == v51 {
										v54 = v51
									} else {
										v54 = v48
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
									v57 = v54 + v26
									if base.Ui64(v57) < base.Ui64(v26) {
										v59 = int64(-1)
									} else {
										v59 = v57
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
									return
								} else {
									v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
									v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
									mBase = m.M
									v47 = m.ExcPending
									if v47 != 0 {
										return
									} else {
										v48 = v46
										v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
										v51 = int64(0)
										if v26 == v51 {
											v54 = v51
										} else {
											v54 = v48
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
										v57 = v54 + v26
										if base.Ui64(v57) < base.Ui64(v26) {
											v59 = int64(-1)
										} else {
											v59 = v57
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
										return
									}
								}
							}
						} else {
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
							v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
							mBase = m.M
							v47 = m.ExcPending
							if v47 != 0 {
								return
							} else {
								v48 = v46
								v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
								v51 = int64(0)
								if v26 == v51 {
									v54 = v51
								} else {
									v54 = v48
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
								v57 = v54 + v26
								if base.Ui64(v57) < base.Ui64(v26) {
									v59 = int64(-1)
								} else {
									v59 = v57
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
								return
							}
						}
					}
				} else {
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
					v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, v7)
					mBase = m.M
					v25 = m.ExcPending
					if v25 != 0 {
						return
					} else {
						v26 = v24
						v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 4)))
						if v27 == int32(0) {
							v48 = int64(0)
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
							v51 = int64(0)
							if v26 == v51 {
								v54 = v51
							} else {
								v54 = v48
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
							v57 = v54 + v26
							if base.Ui64(v57) < base.Ui64(v26) {
								v59 = int64(-1)
							} else {
								v59 = v57
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
							return
						} else {
							v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 1))))
							if v30&int32(4) == int32(0) {
								v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1428, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
								v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4)))
								v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v27, v37, int32(0))
								mBase = m.M
								v42 = m.ExcPending
								if v42 != 0 {
									return
								} else {
									if v41 != 0 {
										v48 = int64(-1)
										v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
										v51 = int64(0)
										if v26 == v51 {
											v54 = v51
										} else {
											v54 = v48
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
										v57 = v54 + v26
										if base.Ui64(v57) < base.Ui64(v26) {
											v59 = int64(-1)
										} else {
											v59 = v57
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
										return
									} else {
										v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
										v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
										mBase = m.M
										v47 = m.ExcPending
										if v47 != 0 {
											return
										} else {
											v48 = v46
											v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
											v51 = int64(0)
											if v26 == v51 {
												v54 = v51
											} else {
												v54 = v48
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
											v57 = v54 + v26
											if base.Ui64(v57) < base.Ui64(v26) {
												v59 = int64(-1)
											} else {
												v59 = v57
											}
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
											return
										}
									}
								}
							} else {
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
								v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									v48 = v46
									v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
									v51 = int64(0)
									if v26 == v51 {
										v54 = v51
									} else {
										v54 = v48
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
									v57 = v54 + v26
									if base.Ui64(v57) < base.Ui64(v26) {
										v59 = int64(-1)
									} else {
										v59 = v57
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
									return
								}
							}
						}
					}
				}
			}
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 132, 4)))
			v24 = m.T0[v23].(func(*base.Module, int32) int64)(m, v7)
			mBase = m.M
			v25 = m.ExcPending
			if v25 != 0 {
				return
			} else {
				v26 = v24
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 440, 4)))
				if v27 == int32(0) {
					v48 = int64(0)
					v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
					v51 = int64(0)
					if v26 == v51 {
						v54 = v51
					} else {
						v54 = v48
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
					v57 = v54 + v26
					if base.Ui64(v57) < base.Ui64(v26) {
						v59 = int64(-1)
					} else {
						v59 = v57
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
					return
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 68, 1))))
					if v30&int32(4) == int32(0) {
						v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
						v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 1428, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 44, 4)))
						v41 = m.T0[v40].(func(*base.Module, int32, int32, int32) int32)(m, v27, v37, int32(0))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							return
						} else {
							if v41 != 0 {
								v48 = int64(-1)
								v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
								v51 = int64(0)
								if v26 == v51 {
									v54 = v51
								} else {
									v54 = v48
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
								v57 = v54 + v26
								if base.Ui64(v57) < base.Ui64(v26) {
									v59 = int64(-1)
								} else {
									v59 = v57
								}
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
								return
							} else {
								v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
								v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
								mBase = m.M
								v47 = m.ExcPending
								if v47 != 0 {
									return
								} else {
									v48 = v46
									v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
									v51 = int64(0)
									if v26 == v51 {
										v54 = v51
									} else {
										v54 = v48
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
									v57 = v54 + v26
									if base.Ui64(v57) < base.Ui64(v26) {
										v59 = int64(-1)
									} else {
										v59 = v57
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
									return
								}
							}
						}
					} else {
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 132, 4)))
						v46 = m.T0[v45].(func(*base.Module, int32) int64)(m, v27)
						mBase = m.M
						v47 = m.ExcPending
						if v47 != 0 {
							return
						} else {
							v48 = v46
							v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 433, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1400, 1))) = uint8(v49)
							v51 = int64(0)
							if v26 == v51 {
								v54 = v51
							} else {
								v54 = v48
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1392, 8))) = v54
							v57 = v54 + v26
							if base.Ui64(v57) < base.Ui64(v26) {
								v59 = int64(-1)
							} else {
								v59 = v57
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1384, 8))) = v59
							return
						}
					}
				}
			}
		}
	}
}
