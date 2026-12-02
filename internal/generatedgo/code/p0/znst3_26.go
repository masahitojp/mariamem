package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__26__sortIRNS_6__lessIaaEEPaEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v7 int32
	_ = v7
	v7 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPaLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, l0, l1, int32(62)-base.I32_clz(l1-l0)<<(uint(v7)%32), v7)
	return
}
func F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v3 != 0 {
			v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v6)
			mBase = m.M
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIK9page_id_t11page_recv_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v12)
			mBase = m.M
			F___wrap_free(m, v9)
			mBase = m.M
		} else {
		}
		if l1 == int32(0) {
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v18 == int32(0) {
			} else {
				v22 = F_malloc_usable_size(m, l1)
				mBase = m.M
				v25 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v22))
			}
		}
		F_dlfree(m, l1)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int64
	_ = v25
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v3 != 0 {
			v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v6)
			mBase = m.M
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEE12ut_allocatorIS2_Lb1EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v12)
			mBase = m.M
			F___wrap_free(m, v9)
			mBase = m.M
		} else {
		}
		if l1 == int32(0) {
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v18 == int32(0) {
			} else {
				v22 = F_malloc_usable_size(m, l1)
				mBase = m.M
				v25 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v22))
			}
		}
		F_dlfree(m, l1)
		mBase = m.M
	} else {
	}
	return
}
