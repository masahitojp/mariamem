package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK19Type_collection_std20aggregate_for_resultEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}
func F__ZNK19Type_collection_std24aggregate_for_comparisonEPK12Type_handlerS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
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
	var v27 int32
	_ = v27
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 56, 4)))
	v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l1)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 56, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int32)(m, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v8|v14 == int32(0) {
				return int32(18770124)
			} else {
				if v8 != int32(2) {
					v27 = int32(3)
					if base.B2i32(v8 != v27)&base.B2i32(v14 != v27) == int32(0) {
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
						return v35
					} else {
						v37 = int32(5)
						v38 = base.B2i32(v8 == v37)
						v39 = int32(0)
						if base.B2i32(v38 == v39)&base.B2i32(v14 != v37) == v39 {
							if base.B2i32(v14 == int32(5)) != v38 {
								if v14 == int32(5) {
									v52 = l2
								} else {
									v52 = l1
								}
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 120, 4)))
								v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
								mBase = m.M
								v56 = m.ExcPending
								if v56 != 0 {
									return int32(0)
								} else {
									if v55 == int32(18769956) {
										v59 = int32(18769968)
									} else {
										v59 = v52
									}
									return v59
								}
							} else {
								v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
								v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l1)
								mBase = m.M
								v65 = m.ExcPending
								if v65 != 0 {
									return int32(0)
								} else {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
									v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 28, 4)))
									v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, l2)
									mBase = m.M
									v69 = m.ExcPending
									if v69 != 0 {
										return int32(0)
									} else {
										if v64 != v68 {
											v71 = int32(18769968)
										} else {
											v71 = l1
										}
										return v71
									}
								}
							}
						} else {
							v73 = int32(18769884)
							if base.B2i32(v14 == int32(0))&base.B2i32(v8 == int32(2)) != 0 {
								v94 = v73
							} else {
								if base.B2i32(v8 == int32(0))&base.B2i32(v14 == int32(2)) != 0 {
									v94 = v73
								} else {
									switch v8 - int32(2) {
									case 0, 2:
										if (v14-int32(2))&int32(-3) != 0 {
											v93 = int32(18769848)
										} else {
											v93 = int32(18769884)
										}
										v94 = v93
									default:
										v94 = int32(18769848)
									}
								}
							}
							return v94
						}
					}
				} else {
					if v14 != int32(2) {
						v27 = int32(3)
						if base.B2i32(v8 != v27)&base.B2i32(v14 != v27) == int32(0) {
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16994972, 0, 4)))
							return v35
						} else {
							v37 = int32(5)
							v38 = base.B2i32(v8 == v37)
							v39 = int32(0)
							if base.B2i32(v38 == v39)&base.B2i32(v14 != v37) == v39 {
								if base.B2i32(v14 == int32(5)) != v38 {
									if v14 == int32(5) {
										v52 = l2
									} else {
										v52 = l1
									}
									v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
									v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 120, 4)))
									v55 = m.T0[v54].(func(*base.Module, int32) int32)(m, v52)
									mBase = m.M
									v56 = m.ExcPending
									if v56 != 0 {
										return int32(0)
									} else {
										if v55 == int32(18769956) {
											v59 = int32(18769968)
										} else {
											v59 = v52
										}
										return v59
									}
								} else {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 28, 4)))
									v64 = m.T0[v63].(func(*base.Module, int32) int32)(m, l1)
									mBase = m.M
									v65 = m.ExcPending
									if v65 != 0 {
										return int32(0)
									} else {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 28, 4)))
										v68 = m.T0[v67].(func(*base.Module, int32) int32)(m, l2)
										mBase = m.M
										v69 = m.ExcPending
										if v69 != 0 {
											return int32(0)
										} else {
											if v64 != v68 {
												v71 = int32(18769968)
											} else {
												v71 = l1
											}
											return v71
										}
									}
								}
							} else {
								v73 = int32(18769884)
								if base.B2i32(v14 == int32(0))&base.B2i32(v8 == int32(2)) != 0 {
									v94 = v73
								} else {
									if base.B2i32(v8 == int32(0))&base.B2i32(v14 == int32(2)) != 0 {
										v94 = v73
									} else {
										switch v8 - int32(2) {
										case 0, 2:
											if (v14-int32(2))&int32(-3) != 0 {
												v93 = int32(18769848)
											} else {
												v93 = int32(18769884)
											}
											v94 = v93
										default:
											v94 = int32(18769848)
										}
									}
								}
								return v94
							}
						}
					} else {
						return int32(18769752)
					}
				}
			}
		}
	}
}
