package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL27innodb_cmp_per_index_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	v5 = int32(27744909)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744909, 0, 1))))
	if v8 != 0 {
		v36 = v6
	} else {
		v9 = int32(0)
		if v6 == v9 {
			v36 = v9
		} else {
			v13 = F___pthread_mutex_unlock(m, int32(27406416))
			mBase = m.M
			v15 = F___pthread_mutex_lock(m, int32(27744980))
			mBase = m.M
			v16 = int32(27619264)
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619268, 0, 4)))
			if v18 != 0 {
				v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
				F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v16, v19)
				mBase = m.M
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4)))
				F__ZNSt3__26__treeINS_12__value_typeIy15page_zip_stat_tEENS_19__map_value_compareIyS3_NS_4lessIyEELb1EEE12ut_allocatorIS3_Lb1EEE7destroyEPNS_11__tree_nodeIS3_PvEE(m, v16, v21)
				mBase = m.M
				F___wrap_free(m, v18)
				mBase = m.M
			} else {
			}
			v25 = int32(27619268)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619264, 0, 4))) = v25
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27619268, 0, 8))) = int64(0)
			v31 = F___pthread_mutex_unlock(m, int32(27744980))
			mBase = m.M
			v33 = F___pthread_mutex_lock(m, int32(27406416))
			mBase = m.M
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 1))))
			v36 = v34
		}
	}
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744909, 0, 1))) = uint8(base.B2i32(v36 != int32(0)))
	return
}
