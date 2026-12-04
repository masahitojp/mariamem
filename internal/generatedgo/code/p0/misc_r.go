package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_read_array(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v65 int32
	_ = v65
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(8589934596)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v14 + int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(8)
	v21 = l0 - int32(-64)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 28, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	if v22&int32(512) == int32(0) {
		v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
		if base.Ui32(v25) < base.Ui32(v33) {
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36*v25)), 0, 4))) = int32(8)
			v65 = int32(0)
			m.G0 = v8 + int32(16)
			return v65
		} else {
			v42 = int32(0)
			v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
			if v43&int32(2) != 0 {
				v65 = v42
				m.G0 = v8 + int32(16)
				return v65
			} else {
				v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
				v47 = F_mem_root_allocate_dynamic(m, v46, v21, v25)
				mBase = m.M
				v50 = m.ExcPending
				if v50 != 0 {
					return int32(0)
				} else {
					if v47 != 0 {
						v65 = v42
					} else {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v51 + int32(1)
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						if v55 == int32(0) {
							v65 = v42
						} else {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
							base.MemoryCopy(m, v58+v55*v25, v8+int32(12), v55)
							v65 = v42
						}
					}
					m.G0 = v8 + int32(16)
					return v65
				}
			}
		}
	} else {
		if v25 < int32(32) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
			if base.Ui32(v25) < base.Ui32(v33) {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
				v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35+v36*v25)), 0, 4))) = int32(8)
				v65 = int32(0)
				m.G0 = v8 + int32(16)
				return v65
			} else {
				v42 = int32(0)
				v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 93, 1))))
				if v43&int32(2) != 0 {
					v65 = v42
					m.G0 = v8 + int32(16)
					return v65
				} else {
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
					v47 = F_mem_root_allocate_dynamic(m, v46, v21, v25)
					mBase = m.M
					v50 = m.ExcPending
					if v50 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v65 = v42
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v51 + int32(1)
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							if v55 == int32(0) {
								v65 = v42
							} else {
								v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
								base.MemoryCopy(m, v58+v55*v25, v8+int32(12), v55)
								v65 = v42
							}
						}
						m.G0 = v8 + int32(16)
						return v65
					}
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = int32(-7)
			v65 = int32(1)
			m.G0 = v8 + int32(16)
			return v65
		}
	}
}
func F_read_false(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(6)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v10<<(uint(int32(2))%32))), 0, 4)))
		v16 = v14
	} else {
		v16 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(5)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v16
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v22 = l0 + int32(8)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, v20, v22, v23, v24)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v26
		if v26 <= int32(0) {
			v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if base.Ui32(v88) < base.Ui32(v89) {
				v91 = int32(-1)
			} else {
				v91 = int32(-3)
			}
			v93 = v91
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
			return v93
		} else {
			v33 = int32(-4)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			if v34 != int32(97) {
				v93 = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
				return v93
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = v37 + v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v38
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32) int32)(m, v40, v22, v38, v41)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v43
					if v43 <= int32(0) {
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if base.Ui32(v88) < base.Ui32(v89) {
							v91 = int32(-1)
						} else {
							v91 = int32(-3)
						}
						v93 = v91
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
						return v93
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						if v48 != int32(108) {
							v93 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
							return v93
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v52 = v51 + v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v52
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, v22, v52, v55)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v57
								if v57 <= int32(0) {
									v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if base.Ui32(v88) < base.Ui32(v89) {
										v91 = int32(-1)
									} else {
										v91 = int32(-3)
									}
									v93 = v91
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
									return v93
								} else {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									if v62 != int32(115) {
										v93 = v33
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
										return v93
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										v66 = v65 + v57
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v66
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
										v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
										v71 = m.T0[v70].(func(*base.Module, int32, int32, int32, int32) int32)(m, v68, v22, v66, v69)
										mBase = m.M
										v72 = m.ExcPending
										if v72 != 0 {
											return int32(0)
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v71
											if v71 <= int32(0) {
												v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
												v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
												if base.Ui32(v88) < base.Ui32(v89) {
													v91 = int32(-1)
												} else {
													v91 = int32(-3)
												}
												v93 = v91
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
												return v93
											} else {
												v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
												if v76 != int32(101) {
													v93 = v33
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v93
													return v93
												} else {
													v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v79 + v71
													return int32(0)
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_read_true(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(5)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	if v9 != 0 {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+v10<<(uint(int32(2))%32))), 0, 4)))
		v16 = v14
	} else {
		v16 = int32(0)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4))) = int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v16
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v22 = l0 + int32(8)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v26 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, v20, v22, v23, v24)
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v26
		if v26 <= int32(0) {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			if base.Ui32(v74) < base.Ui32(v75) {
				v77 = int32(-1)
			} else {
				v77 = int32(-3)
			}
			v79 = v77
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79
			return v79
		} else {
			v33 = int32(-4)
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
			if v34 != int32(114) {
				v79 = v33
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79
				return v79
			} else {
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v38 = v37 + v26
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v38
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				v43 = m.T0[v42].(func(*base.Module, int32, int32, int32, int32) int32)(m, v40, v22, v38, v41)
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v43
					if v43 <= int32(0) {
						v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						if base.Ui32(v74) < base.Ui32(v75) {
							v77 = int32(-1)
						} else {
							v77 = int32(-3)
						}
						v79 = v77
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79
						return v79
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
						if v48 != int32(117) {
							v79 = v33
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79
							return v79
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v52 = v51 + v43
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v52
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
							v57 = m.T0[v56].(func(*base.Module, int32, int32, int32, int32) int32)(m, v54, v22, v52, v55)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return int32(0)
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v57
								if v57 <= int32(0) {
									v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
									if base.Ui32(v74) < base.Ui32(v75) {
										v77 = int32(-1)
									} else {
										v77 = int32(-3)
									}
									v79 = v77
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79
									return v79
								} else {
									v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
									if v62 != int32(101) {
										v79 = v33
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v79
										return v79
									} else {
										v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v65 + v57
										return int32(0)
									}
								}
							}
						}
					}
				}
			}
		}
	}
}
func F_refineSuites(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v178 int32
	_ = v178
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v214 int32
	_ = v214
	var v220 int32
	_ = v220
	v5 = int32(0)
	v15 = m.G0
	v17 = v15 - int32(304)
	m.G0 = v17
	base.MemoryFill(m, v17, v5, int32(300))
	if l3 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v220)
	base.MemoryCopy(m, l2+int32(4), v17, int32(300))
	m.G0 = v17 + int32(304)
	return
L2:
	;
	v198 = int32(0)
	goto L41
L3:
	;
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v22 == int32(0) {
		v220 = v5
		goto L1
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v100 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v100 == int32(0) {
		v220 = v5
		goto L1
	} else {
		goto L21
	}
L6:
	;
	v25 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 2))))
	if v25 == int32(0) {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	v28 = int32(4)
	v37 = v5
	v40 = v5
	goto L8
L8:
	;
	v46 = v40 + (l1 + v28)
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 1))))
	v53 = int32(0)
	goto L11
L9:
	;
	v220 = v94
	goto L1
L10:
	;
	v98 = (v40 + int32(2)) & int32(65535)
	if base.Ui32(v98) < base.Ui32(v22) {
		v37 = v94
		v40 = v98
		goto L8
	} else {
		goto L20
	}
L11:
	;
	v63 = l0 + v28 + v53
	v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 0, 1))))
	if v47 == v64 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v75 = int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v37&v75)), 0, 1))) = uint8(v47)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+(v37+int32(1))&v75)), 0, 1))) = uint8(v66)
	v85 = int32(300)
	v87 = v37 + int32(2)
	if v87&v75 == v85 {
		v220 = v85
		goto L1
	} else {
		goto L19
	}
L13:
	;
	goto L12
L14:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 1, 1))))
	v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 1, 1))))
	if v66 == v67 {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v73 = (v53 + int32(2)) & int32(65535)
	if base.Ui32(v73) < base.Ui32(v25) {
		v53 = v73
		goto L11
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	v94 = v37
	goto L10
L19:
	;
	v94 = v87
	goto L10
L20:
	;
	goto L9
L21:
	;
	v103 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	if v103 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v104 = int32(4)
	v113 = v5
	v114 = v5
	goto L25
L23:
	;
	goto L24
L24:
	;
	v178 = int32(0)
	goto L38
L25:
	;
	v122 = v113 + (l0 + v104)
	v123 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
	v129 = int32(0)
	goto L28
L26:
	;
	v220 = v169
	goto L1
L27:
	;
	v174 = (v113 + int32(2)) & int32(65535)
	if base.Ui32(v174) < base.Ui32(v100) {
		v113 = v174
		v114 = v169
		goto L25
	} else {
		goto L37
	}
L28:
	;
	v139 = l1 + v104 + v129
	v140 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 0, 1))))
	if v140 == v123 {
		goto L31
	} else {
		goto L32
	}
L29:
	;
	v151 = int32(65535)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+v114&v151)), 0, 1))) = uint8(v123)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+(v114+int32(1))&v151)), 0, 1))) = uint8(v142)
	v161 = int32(300)
	v163 = v114 + int32(2)
	if v163&v151 == v161 {
		v220 = v161
		goto L1
	} else {
		goto L36
	}
L30:
	;
	goto L29
L31:
	;
	v142 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 1, 1))))
	v143 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 1, 1))))
	if v142 == v143 {
		goto L30
	} else {
		goto L34
	}
L32:
	;
	goto L33
L33:
	;
	v149 = (v129 + int32(2)) & int32(65535)
	if base.Ui32(v149) < base.Ui32(v103) {
		v129 = v149
		goto L28
	} else {
		goto L35
	}
L34:
	;
	goto L33
L35:
	;
	v169 = v114
	goto L27
L36:
	;
	v169 = v163
	goto L27
L37:
	;
	goto L26
L38:
	;
	v194 = (v178 + int32(2)) & int32(65535)
	if base.Ui32(v194) < base.Ui32(v100) {
		v178 = v194
		goto L38
	} else {
		goto L40
	}
L39:
	;
	v220 = v5
	goto L1
L40:
	;
	goto L39
L41:
	;
	v214 = (v198 + int32(2)) & int32(65535)
	if base.Ui32(v214) < base.Ui32(v22) {
		v198 = v214
		goto L41
	} else {
		goto L43
	}
L42:
	;
	v220 = v5
	goto L1
L43:
	;
	goto L42
}
func F_reinit_io_cache(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v88 int32
	_ = v88
	var v93 int64
	_ = v93
	var v95 int32
	_ = v95
	var v101 int32
	_ = v101
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v134 int32
	_ = v134
	var v139 int32
	_ = v139
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v148 int32
	_ = v148
	var v151 int32
	_ = v151
	var v153 int32
	_ = v153
	var v179 int32
	_ = v179
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v206 int32
	_ = v206
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v219 int32
	_ = v219
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v246 int32
	_ = v246
	if l3 != 0 {
		goto L11
	} else {
		goto L12
	}
L1:
	;
	return base.I32_extend8_s(v246)
L2:
	;
	v246 = int32(0)
	goto L1
L3:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v237 & int32(-513)
	goto L2
L4:
	;
	v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v233 | int32(512)
	goto L2
L5:
	;
	if base.Ui32(int32(2)) < base.Ui32(l1-int32(1)) {
		goto L3
	} else {
		goto L61
	}
L6:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 76, 4)))
	if v214 != 0 {
		goto L55
	} else {
		goto L56
	}
L7:
	;
	v200 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v200&int32(64) == int32(0) {
		goto L6
	} else {
		goto L54
	}
L8:
	;
	v188 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v188&int32(64) == int32(0) {
		goto L6
	} else {
		goto L53
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = l1
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
	v179 = l0 + int32(96)
	switch l1 - int32(1) {
	case 0:
		v184 = v179
		goto L8
	case 1:
		v197 = l0 + int32(100)
		goto L7
	case 2:
		goto L52
	case 3:
		goto L6
	default:
		goto L5
	}
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v18 + base.I32_wrap_i64(l2-v8)
	goto L9
L11:
	;
	if l1 != int32(1) {
		goto L25
	} else {
		goto L26
	}
L12:
	;
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(l2) < base.Ui64(v8) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v12 == int32(2) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v15 = int32(40)
	goto L16
L15:
	;
	v15 = int32(16)
	goto L16
L16:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v15)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	if base.Ui64(v8+base.I64_extend_i32_s(v17-v18)) < base.Ui64(l2) {
		goto L11
	} else {
		goto L17
	}
L17:
	;
	if l1 != int32(1) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if l1 != int32(2) {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	if v12 != int32(2) {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v27
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = base.B2i32(v29 != int32(-1))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v8 + base.I64_extend_i32_s(v27-v18)
	goto L10
L21:
	;
	if v12 == int32(1) {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v43 + v44
	goto L24
L23:
	;
	goto L24
L24:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(4294967295)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v18 + base.I32_wrap_i64(l2-v8)
	v197 = l0 + int32(100)
	goto L7
L25:
	;
	if l3 != 0 {
		goto L34
	} else {
		goto L35
	}
L26:
	;
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v66 == int32(2) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v86
	goto L25
L28:
	;
	v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v86 = v69 + base.I64_extend_i32_s(v70-v71)
	goto L27
L29:
	;
	goto L30
L30:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v75&int32(64) != 0 {
		goto L25
	} else {
		goto L31
	}
L31:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	v82 = F_my_seek(m, v78, int64(0), int32(2), int32(0))
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(0)
L33:
	;
	v86 = v82
	goto L27
L34:
	;
	v112 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = v112
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = l2
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = v115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v115
	if l1 == v112 {
		goto L42
	} else {
		goto L43
	}
L35:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v88 != int32(2) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	if l1 != int32(2) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v101 & int32(-2097153)
	v106 = F_my_b_flush_io_cache(m, l0, int32(1))
	mBase = m.M
	v107 = m.ExcPending
	if v107 != 0 {
		goto L32
	} else {
		goto L40
	}
L38:
	;
	v93 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if base.Ui64(l2) <= base.Ui64(v93) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v95 + base.I32_wrap_i64(l2-v93)
	goto L37
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4))) = v101
	if v106 != 0 {
		v246 = v106
		goto L1
	} else {
		goto L41
	}
L41:
	;
	goto L34
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 136, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v115
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8))) = int64(0)
	v184 = l0 + int32(96)
	goto L8
L43:
	;
	goto L44
L44:
	;
	v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v130&int32(64) != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(-1)
	goto L9
L46:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v133 + v134
	if l2 == int64(0) {
		goto L45
	} else {
		goto L49
	}
L47:
	;
	goto L48
L48:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4))) = v115 + v153 - base.I32_wrap_i64(l2)&int32(4095)
	goto L45
L49:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 124, 4)))
	if v139 == int32(-1) {
		goto L45
	} else {
		goto L50
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v115
	v143 = int32(0)
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999476, 0, 4)))
	v147 = m.T0[v146].(func(*base.Module, int32, int32, int32) int32)(m, l0, v143, v143)
	mBase = m.M
	v148 = m.ExcPending
	if v148 != 0 {
		goto L32
	} else {
		goto L51
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4))) = int32(1)
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4))) = v151
	goto L45
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 0, 4))) = int32(780)
	goto L4
L53:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999476, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 0, 4))) = v194
	goto L4
L54:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999480, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 4))) = v206
	goto L4
L55:
	;
	v215 = int32(781)
	goto L57
L56:
	;
	v215 = int32(782)
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 100, 4))) = v215
	if v214 != 0 {
		goto L58
	} else {
		goto L59
	}
L58:
	;
	v219 = int32(783)
	goto L60
L59:
	;
	v219 = int32(784)
	goto L60
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4))) = v219
	goto L5
L61:
	;
	goto L4
}
func F_repartition_key_cache_internal(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v119 int32
	_ = v119
	v9 = int32(0)
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
	if v13 == v9 {
		return int32(-1)
	} else {
		if l7 != 0 {
			v20 = F___pthread_mutex_lock(m, l0+int32(76))
			mBase = m.M
		} else {
		}
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
		v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v21, l1, int32(0), l3, l4, l5)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))))
			if v29 != 0 {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 32, 4)))
				m.T0[v33].(func(*base.Module, int32, int32))(m, v30, int32(1))
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					if v36 != 0 {
						F_my_free(m, v36)
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(0)
							v41 = int32(0)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v41)
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895548, 0, 4)))
							if l6 == int32(0) {
								v50 = F_my_malloc(m, int32(216), int32(0))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									return int32(0)
								} else {
									if v50 == int32(0) {
										v114 = v9
										if l7 != 0 {
											v119 = F___pthread_mutex_unlock(m, l0+int32(76))
											mBase = m.M
										} else {
										}
										return v114
									} else {
										v54 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v54)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
										v59 = int32(18541992)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v59
										v61 = int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v61)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541992, 0, 4)))
										v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v50, l1, l2, l3, l4, l5)
										mBase = m.M
										v70 = m.ExcPending
										if v70 != 0 {
											return int32(0)
										} else {
											v99 = v54
											v100 = v50
											v101 = v69
											v102 = l0 + int32(65)
											v103 = int32(4)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v99
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v103)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
											if v101 <= int32(0) {
												v114 = v101
											} else {
												v110 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
												v114 = v101
											}
											if l7 != 0 {
												v119 = F___pthread_mutex_unlock(m, l0+int32(76))
												mBase = m.M
											} else {
											}
											return v114
										}
									}
								}
							} else {
								v73 = F_my_malloc(m, int32(20), int32(0))
								mBase = m.M
								v74 = m.ExcPending
								if v74 != 0 {
									return int32(0)
								} else {
									if v73 == int32(0) {
										v114 = v9
										if l7 != 0 {
											v119 = F___pthread_mutex_unlock(m, l0+int32(76))
											mBase = m.M
										} else {
										}
										return v114
									} else {
										v77 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18542032)
										v81 = int32(1)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v81
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v81)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v73
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4))) = l6
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v77)
										v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
										v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v73, l1, l2, l3, l4, l5)
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
											return int32(0)
										} else {
											v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
											if v95 != 0 {
												v96 = int32(8)
											} else {
												v96 = int32(4)
											}
											v99 = v95
											v100 = v73
											v101 = v91
											v102 = l0 + int32(65)
											v103 = v96
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v99
											v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v103)), 0, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
											if v101 <= int32(0) {
												v114 = v101
											} else {
												v110 = int32(1)
												*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
												v114 = v101
											}
											if l7 != 0 {
												v119 = F___pthread_mutex_unlock(m, l0+int32(76))
												mBase = m.M
											} else {
											}
											return v114
										}
									}
								}
							}
						}
					} else {
						v41 = int32(0)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v41)
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895548, 0, 4)))
						if l6 == int32(0) {
							v50 = F_my_malloc(m, int32(216), int32(0))
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								if v50 == int32(0) {
									v114 = v9
									if l7 != 0 {
										v119 = F___pthread_mutex_unlock(m, l0+int32(76))
										mBase = m.M
									} else {
									}
									return v114
								} else {
									v54 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v54)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
									v59 = int32(18541992)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v59
									v61 = int32(1)
									*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v61)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
									v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541992, 0, 4)))
									v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v50, l1, l2, l3, l4, l5)
									mBase = m.M
									v70 = m.ExcPending
									if v70 != 0 {
										return int32(0)
									} else {
										v99 = v54
										v100 = v50
										v101 = v69
										v102 = l0 + int32(65)
										v103 = int32(4)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v99
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v103)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
										if v101 <= int32(0) {
											v114 = v101
										} else {
											v110 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
											v114 = v101
										}
										if l7 != 0 {
											v119 = F___pthread_mutex_unlock(m, l0+int32(76))
											mBase = m.M
										} else {
										}
										return v114
									}
								}
							}
						} else {
							v73 = F_my_malloc(m, int32(20), int32(0))
							mBase = m.M
							v74 = m.ExcPending
							if v74 != 0 {
								return int32(0)
							} else {
								if v73 == int32(0) {
									v114 = v9
									if l7 != 0 {
										v119 = F___pthread_mutex_unlock(m, l0+int32(76))
										mBase = m.M
									} else {
									}
									return v114
								} else {
									v77 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18542032)
									v81 = int32(1)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v81
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v81)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v73
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4))) = l6
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v77)
									v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
									v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v73, l1, l2, l3, l4, l5)
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
										return int32(0)
									} else {
										v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
										if v95 != 0 {
											v96 = int32(8)
										} else {
											v96 = int32(4)
										}
										v99 = v95
										v100 = v73
										v101 = v91
										v102 = l0 + int32(65)
										v103 = v96
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v99
										v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v103)), 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
										if v101 <= int32(0) {
											v114 = v101
										} else {
											v110 = int32(1)
											*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
											v114 = v101
										}
										if l7 != 0 {
											v119 = F___pthread_mutex_unlock(m, l0+int32(76))
											mBase = m.M
										} else {
										}
										return v114
									}
								}
							}
						}
					}
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895548, 0, 4)))
				if l6 == int32(0) {
					v50 = F_my_malloc(m, int32(216), int32(0))
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						if v50 == int32(0) {
							v114 = v9
							if l7 != 0 {
								v119 = F___pthread_mutex_unlock(m, l0+int32(76))
								mBase = m.M
							} else {
							}
							return v114
						} else {
							v54 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 1))) = uint8(v54)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v54
							v59 = int32(18541992)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v59
							v61 = int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 2))) = uint16(v61)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18541992, 0, 4)))
							v69 = m.T0[v68].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v50, l1, l2, l3, l4, l5)
							mBase = m.M
							v70 = m.ExcPending
							if v70 != 0 {
								return int32(0)
							} else {
								v99 = v54
								v100 = v50
								v101 = v69
								v102 = l0 + int32(65)
								v103 = int32(4)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v99
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v103)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
								if v101 <= int32(0) {
									v114 = v101
								} else {
									v110 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
									v114 = v101
								}
								if l7 != 0 {
									v119 = F___pthread_mutex_unlock(m, l0+int32(76))
									mBase = m.M
								} else {
								}
								return v114
							}
						}
					}
				} else {
					v73 = F_my_malloc(m, int32(20), int32(0))
					mBase = m.M
					v74 = m.ExcPending
					if v74 != 0 {
						return int32(0)
					} else {
						if v73 == int32(0) {
							v114 = v9
							if l7 != 0 {
								v119 = F___pthread_mutex_unlock(m, l0+int32(76))
								mBase = m.M
							} else {
							}
							return v114
						} else {
							v77 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 1))) = uint8(v77)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = int32(18542032)
							v81 = int32(1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v81
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 1))) = uint8(v81)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v73
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4))) = l6
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 65, 1))) = uint8(v77)
							v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 4)))
							v91 = m.T0[v90].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v73, l1, l2, l3, l4, l5)
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
								return int32(0)
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 16, 4)))
								if v95 != 0 {
									v96 = int32(8)
								} else {
									v96 = int32(4)
								}
								v99 = v95
								v100 = v73
								v101 = v91
								v102 = l0 + int32(65)
								v103 = v96
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4))) = v99
								v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100+v103)), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4))) = v106
								if v101 <= int32(0) {
									v114 = v101
								} else {
									v110 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 0, 1))) = uint8(v110)
									v114 = v101
								}
								if l7 != 0 {
									v119 = F___pthread_mutex_unlock(m, l0+int32(76))
									mBase = m.M
								} else {
								}
								return v114
							}
						}
					}
				}
			}
		}
	}
}
func F_rewind(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v75 int32
	_ = v75
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
	if int32(0) <= v3 {
		v10 = m.G1
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 4)))
		if v14 == v15&int32(-1073741825) {
			v64 = int32(0)
		} else {
			v22 = l0 + int32(72)
			v23 = int32(0)
			v25 = base.AtomicRmwCmpxchg32(m, v22, v23, v23, v14)
			if v25 == v23 {
			} else {
				v28 = int32(0)
				v30 = v14 | int32(1073741824)
				v32 = base.AtomicRmwCmpxchg32(m, v22, v28, v28, v30)
				if v32 == v28 {
				} else {
					v35 = v32
					for {
						if v35&int32(1073741824) != 0 {
							v47 = v35
							F___wait(m, v22, int32(0), v47)
							mBase = m.M
						} else {
							v43 = v35 | int32(1073741824)
							v45 = base.AtomicRmwCmpxchg32(m, v22, int32(0), v35, v43)
							if v45 != v35 {
							} else {
								v47 = v43
								F___wait(m, v22, int32(0), v47)
								mBase = m.M
							}
						}
						v51 = int32(0)
						v53 = base.AtomicRmwCmpxchg32(m, v22, v51, v51, v30)
						if v53 != 0 {
							v35 = v53
							continue
						} else {
							break
						}
						break
					}
				}
			}
			v64 = int32(1)
		}
		F___fseeko_unlocked(m, l0)
		mBase = m.M
		v66 = m.ExcPending
		if v66 != 0 {
			return
		} else {
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v67 & int32(-33)
			if v64 == int32(0) {
				return
			} else {
				v75 = l0 + int32(72)
				for {
					v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 0, 4)))
					v79 = int32(0)
					v81 = base.AtomicRmwCmpxchg32(m, v75, v79, v78, v79)
					if v78 != v81 {
						continue
					} else {
						break
					}
					break
				}
				if v78&int32(1073741824) != 0 {
					F___wasilibc_futex_wake_wasix(m, v75, int32(1))
					mBase = m.M
				} else {
				}
				return
			}
		}
	} else {
		F___fseeko_unlocked(m, l0)
		mBase = m.M
		v88 = m.ExcPending
		if v88 != 0 {
			return
		} else {
			v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v89 & int32(-33)
			return
		}
	}
}
func F_rmdir(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v12 = m.G1
	v14 = v12 + int32(328)
	v17 = F___wasilibc_find_relpath_alloc(m, l0, v7+int32(12), v14, v12+int32(332))
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		return int32(0)
	} else {
		if v17 == int32(-1) {
			v23 = m.G1
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = int32(44)
			v28 = int32(-1)
		} else {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
			v27 = F___wasilibc_nocwd___wasilibc_rmdirat(m, v17, v26)
			mBase = m.M
			v28 = v27
		}
		m.G0 = v7 + int32(16)
		return v28
	}
}
func F_root_free_to_savepoint(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	if v6 != 0 {
		v9 = v6
		for {
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v11 - int32(16)
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
			if v15 != 0 {
				v9 = v15
				continue
			} else {
				break
			}
			break
		}
		v17 = v9
	} else {
		v17 = v5
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v20
	if v20 != 0 {
		v24 = v20
		for {
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4))) = v26 - int32(16)
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			if v30 != 0 {
				v24 = v30
				continue
			} else {
				break
			}
			break
		}
		v32 = v24
	} else {
		v32 = v17
	}
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4))) = v35
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v37
	if v32 == v5 {
		v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 2))))
		v42 = v41
	} else {
		v42 = int32(0)
	}
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 2))) = uint16(v42)
	return
}
func F_routine_scalar(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int64
	_ = v23
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v83 int32
	_ = v83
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
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v111 int32
	_ = v111
	v7 = m.G0
	v9 = v7 - int32(32)
	m.G0 = v9
	v12 = F_routine_result(m, l0, l1, l3)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v9 + int32(32)
	return v111
L2:
	;
	return int32(0)
L3:
	;
	if v12 == int32(0) {
		v111 = int32(-1)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v18 = F_mysql_fetch_row(m, v12)
	mBase = m.M
	v19 = m.ExcPending
	if v19 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 76, 4)))
	if v20 != int32(1) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v68 = int32(0)
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8954320, 0, 4)))
	if l0 == v68 {
		goto L24
	} else {
		goto L25
	}
L7:
	;
	F_mysql_free_result(m, v12)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L2
	} else {
		goto L22
	}
L8:
	;
	v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 8)))
	if v23 != int64(1) {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	if v18 == int32(0) {
		goto L7
	} else {
		goto L10
	}
L10:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v28 == int32(0) {
		goto L7
	} else {
		goto L11
	}
L11:
	;
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 1))))
	if v34 == int32(0) {
		v57 = v33
		v58 = v34
		goto L13
	} else {
		goto L14
	}
L12:
	;
	F_mysql_free_result(m, v12)
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L2
	} else {
		goto L20
	}
L13:
	;
	goto L12
L14:
	;
	if v33 != v34 {
		v57 = v33
		v58 = v34
		goto L13
	} else {
		goto L15
	}
L15:
	;
	v38 = int32(1)
	v42 = v28 + v38
	v43 = l2 + v38
	goto L16
L16:
	;
	v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 0, 1))))
	v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 1))))
	if v47 == int32(0) {
		v57 = v46
		v58 = v47
		goto L13
	} else {
		goto L18
	}
L17:
	;
	v57 = v46
	v58 = v47
	goto L13
L18:
	;
	v50 = int32(1)
	if v46 == v47 {
		v42 = v42 + v50
		v43 = v43 + v50
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	if v58-v57 != 0 {
		goto L6
	} else {
		goto L21
	}
L21:
	;
	v111 = int32(0)
	goto L1
L22:
	;
	goto L6
L23:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(20))), 0, 4))) = int32(8699686)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9+int32(16))), 0, 4))) = v91
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 12, 4))) = int32(8432305)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4))) = v90
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = l3
	v105 = F_fprintf(m, v70, int32(8949482), v9)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L2
	} else {
		goto L39
	}
L24:
	;
	v89 = v68
	v90 = int32(8822430)
	v91 = int32(8551340)
	goto L23
L25:
	;
	goto L26
L26:
	;
	if l0 != 0 {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18550828, 0, 4)))
	if l0 != 0 {
		goto L32
	} else {
		goto L33
	}
L28:
	;
	v78 = l0 + int32(88)
	goto L30
L29:
	;
	v78 = int32(27459120)
	goto L30
L30:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4)))
	goto L27
L31:
	;
	if l0 != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	v84 = l0 + int32(607)
	goto L34
L33:
	;
	v84 = v83
	goto L34
L34:
	;
	goto L31
L35:
	;
	v89 = v79
	v90 = v84
	v91 = v88
	goto L23
L36:
	;
	v88 = l0 + int32(95)
	goto L38
L37:
	;
	v88 = int32(27459136)
	goto L38
L38:
	;
	goto L35
L39:
	;
	v111 = int32(-1)
	goto L1
}
