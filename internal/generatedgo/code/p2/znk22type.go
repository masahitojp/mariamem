package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK22Type_collection_vector24aggregate_for_comparisonEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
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
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v30 int32
	_ = v30
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		v13 = base.B2i32(v9 == l0)
		if v9 == l0 {
			v14 = l1
		} else {
			v14 = l2
		}
		if v9 == l0 {
			v16 = l2
		} else {
			v16 = l1
		}
		if v16 == int32(18767492) {
			v19 = v14
		} else {
			v19 = int32(0)
		}
		v20, v20__h = base.Simd_p_i32x4_splat(v16)
		v23, v23__h = 0xffff0000ffff, 0xffff0000ffff
		__sv1, __sv1__h = base.Simd_p_fx480(m, v20, v20__h, 0x11e601c011e6224, 0x11e6058011e6034, v23, v23__h, 0x11e604c011e6040, 0x11e5ff8011e6010)
		if base.Simd_p_v128_any_true(__sv1, __sv1__h) != 0 {
			v30 = v14
		} else {
			v30 = v19
		}
		return v30
	}
}
func F__ZNK22Type_handler_composite13Item_get_dateEP3THDP4ItemPN8Temporal4WarnEP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var v8 int32
	_ = v8
	F_abort(m)
	v8 = m.ExcPending
	if v8 != 0 {
		return
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_composite34make_num_distinct_aggregator_fieldEP11st_mem_rootPK4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v7 int32
	_ = v7
	F_abort(m)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func F__ZNK22Type_handler_datetime232Column_definition_prepare_stage2EP17Column_definitionP7handlery(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = int32(144)
	return int32(0)
}
