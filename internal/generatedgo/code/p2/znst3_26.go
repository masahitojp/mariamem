package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNSt3__26__clocEv(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int64
	_ = v19
	var v24 int32
	_ = v24
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	v2 = m.G0
	v5 = base.AtomicLoad32_8u(m, int32(27462348), int32(0))
	if v5&int32(1) != 0 {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
		return v33
	} else {
		v9 = F___cxa_guard_acquire(m, int32(27462348))
		mBase = m.M
		v12 = m.ExcPending
		if v12 != 0 {
			return int32(0)
		} else {
			if v9 == int32(0) {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
				return v33
			} else {
				v16 = F___newlocale(m, int32(8796173))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					v18 = int32(m.ExcTag)
					v19 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v2
					F___cxa_guard_abort(m, int32(27462348))
					mBase = m.M
					v24 = m.ExcPending
					if v24 != 0 {
					} else {
						{
							m.ExcTag = uint32(v18)
							m.ExcVals[0] = uint64(v19)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4))) = v16
					F___cxa_guard_release(m, int32(27462348))
					mBase = m.M
					v30 = m.ExcPending
					if v30 != 0 {
						return int32(0)
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27462344, 0, 4)))
						return v33
					}
				}
			}
		}
	}
}
func F__ZNSt3__26__sortIRNS_6__lessIccEEPcEEvT0_S5_T_(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var v7 int32
	_ = v7
	v7 = int32(1)
	F__ZNSt3__211__introsortINS_17_ClassicAlgPolicyENS_6ranges4lessEPcLb1EEEvT1_S5_T0_NS_15iterator_traitsIS5_E15difference_typeEb(m, l0, l1, int32(62)-base.I32_clz(l1-l0)<<(uint(v7)%32), v7)
	return
}
func F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v41 int64
	_ = v41
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	if l0 != 0 {
		v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		if v2 != 0 {
			v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v3)
			mBase = m.M
			v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v5)
			mBase = m.M
			v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 31, 1))))
			if v7 < int32(0) {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 28, 4)))
				v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 20, 4)))
				F___wrap_free(m, v11)
				mBase = m.M
			} else {
			}
			F___wrap_free(m, v2)
			mBase = m.M
		} else {
		}
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		if v14 != 0 {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v15)
			mBase = m.M
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIKjN3_x24_04itemEEENS_19__map_value_compareIS2_S5_NS_4lessIS2_EELb1EEE12ut_allocatorIS5_Lb1EEE7destroyEPNS_11__tree_nodeIS5_PvEE(m, v17)
			mBase = m.M
			v19 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 31, 1))))
			if v19 < int32(0) {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 28, 4)))
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4)))
				F___wrap_free(m, v23)
				mBase = m.M
			} else {
			}
			F___wrap_free(m, v14)
			mBase = m.M
		} else {
		}
		v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 31, 1))))
		if v26 < int32(0) {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
			if v30 == int32(0) {
			} else {
				v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v34 == int32(0) {
				} else {
					v38 = F_malloc_usable_size(m, v30)
					mBase = m.M
					v41 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v38))
				}
			}
			F_dlfree(m, v30)
			mBase = m.M
		} else {
		}
		if l0 == int32(0) {
		} else {
			v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
			if v46 == int32(0) {
			} else {
				v50 = F_malloc_usable_size(m, l0)
				mBase = m.M
				v53 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v50))
			}
		}
		F_dlfree(m, l0)
		mBase = m.M
	} else {
	}
	return
}
func F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32) {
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
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v6)
			mBase = m.M
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIjjEENS_19__map_value_compareIjS2_NS_4lessIjEELb1EEENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v12)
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
func F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m *base.Module, l0 int32, l1 int32) {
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
			F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v6)
			mBase = m.M
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, l0, v12)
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
func F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m *base.Module, l0 int32, l1 int32) {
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
			F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v4)
			mBase = m.M
			v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 4, 4)))
			F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v6)
			mBase = m.M
			F___wrap_free(m, v3)
			mBase = m.M
		} else {
		}
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
		if v9 != 0 {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v10)
			mBase = m.M
			v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			F__ZNSt3__26__treeIP14dict_foreign_tNS_4lessIS2_EENS_9allocatorIS2_EEE7destroyEPNS_11__tree_nodeIS2_PvEE(m, l0, v12)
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
