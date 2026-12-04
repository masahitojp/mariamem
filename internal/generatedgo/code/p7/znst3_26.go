package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__26__sortIRNS_6__lessIiiEEPiEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v9 int32
	_ = v9
	v9 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPiLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, l0, l1, int32(62)-base.I32_clz((l1-l0)>>(uint(int32(2))%32))<<(uint(v9)%32), v9)
	return
}
func F__ZNSt3__26__sortIRNS_6__lessIllEEPlEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v9 int32
	_ = v9
	v9 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPlLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, l0, l1, int32(62)-base.I32_clz((l1-l0)>>(uint(int32(2))%32))<<(uint(v9)%32), v9)
	return
}
func F__ZNSt3__26__sortIRNS_6__lessIwwEEPwEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v9 int32
	_ = v9
	v9 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPwLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, l0, l1, int32(62)-base.I32_clz((l1-l0)>>(uint(int32(2))%32))<<(uint(v9)%32), v9)
	return
}
func F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32, l1 int32) {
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
			F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v6)
			mBase = m.M
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIP12dict_table_t20trx_mod_table_time_tEENS_19__map_value_compareIS3_S5_NS_4lessIS3_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, l0, v12)
			mBase = m.M
			F___wrap_free(m, v9)
			mBase = m.M
		} else {
		}
		if l1 == int32(0) {
		} else {
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v18 == int32(0) {
			} else {
				v22 = F_malloc_usable_size(m, l1)
				mBase = m.M
				v25 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v22))
			}
		}
		F_dlfree(m, l1)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v63 int32
	_ = v63
	var v67 int32
	_ = v67
	var v70 int64
	_ = v70
	if l1 != 0 {
		v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v3 != 0 {
			v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v6)
			mBase = m.M
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 72, 4)))
			F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v3+int32(68), v10)
			mBase = m.M
			v12 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 35, 1))))
			if v12 < int32(0) {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 32, 4)))
				v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 24, 4)))
				F___wrap_free(m, v16)
				mBase = m.M
			} else {
			}
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v19 != 0 {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v20)
			mBase = m.M
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIj11file_name_tEENS_19__map_value_compareIjS3_NS_4lessIjEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v22)
			mBase = m.M
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4)))
			F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v19+int32(68), v26)
			mBase = m.M
			v28 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 35, 1))))
			if v28 < int32(0) {
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 24, 4)))
				F___wrap_free(m, v32)
				mBase = m.M
			} else {
			}
			F___wrap_free(m, v19)
			mBase = m.M
		} else {
		}
		v36 = l1 + int32(68)
		v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
		if v37 != 0 {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
			F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v36, v38)
			mBase = m.M
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4)))
			F__ZNSt3__26__treeI7range_t13range_compareNS_9allocatorIS1_EEE7destroyEPNS_11__tree_nodeIS1_PvEE(m, v36, v40)
			mBase = m.M
			F___wrap_free(m, v37)
			mBase = m.M
		} else {
		}
		v43 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 35, 1))))
		if v43 < int32(0) {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
			v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
			if v47 == int32(0) {
			} else {
				v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v51 == int32(0) {
				} else {
					v55 = F_malloc_usable_size(m, v47)
					mBase = m.M
					v58 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v55))
				}
			}
			F_dlfree(m, v47)
			mBase = m.M
		} else {
		}
		if l1 == int32(0) {
		} else {
			v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v63 == int32(0) {
			} else {
				v67 = F_malloc_usable_size(m, l1)
				mBase = m.M
				v70 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v67))
			}
		}
		F_dlfree(m, l1)
		mBase = m.M
	} else {
	}
	return
}
