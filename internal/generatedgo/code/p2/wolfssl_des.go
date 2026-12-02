package p2

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_DES_set_odd_parity(m *base.Module, l0 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, __sv11, __sv11__h, __sv12, __sv12__h
	var v4 int32
	_ = v4
	var v5, v5__h uint64
	_, _ = v5, v5__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	v4 = int32(0)
	v5, v5__h = base.Simd_p_v128_load64_zero(m, l0, v4)
	v23, v23__h = 0x101010101010101, 0x101010101010101
	__sv5, __sv5__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(1))
	__sv6, __sv6__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(2))
	__sv7, __sv7__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(3))
	__sv8, __sv8__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(4))
	__sv9, __sv9__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(5))
	__sv10, __sv10__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(6))
	__sv4, __sv4__h = base.Simd_p_fx374(m, __sv5, __sv5__h, __sv6, __sv6__h, __sv7, __sv7__h, __sv8, __sv8__h, __sv9, __sv9__h, __sv10, __sv10__h, v23, v23__h)
	__sv11, __sv11__h = base.Simd_p_i8x16_shr_u(v5, v5__h, int32(7))
	__sv3, __sv3__h = base.Simd_p_v128_xor(__sv4, __sv4__h, __sv11, __sv11__h)
	__sv12, __sv12__h = base.Simd_p_v128_and(v5, v5__h, 0xfefefefefefefefe, 0xfefefefefefefefe)
	__sv2, __sv2__h = base.Simd_p_v128_or(__sv3, __sv3__h, __sv12, __sv12__h)
	__sv1, __sv1__h = base.Simd_p_v128_xor(__sv2, __sv2__h, v23, v23__h)
	base.Simd_p_v128_store64_lane(m, l0, v4, v4, __sv1, __sv1__h)
	return
}
