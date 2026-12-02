package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN14select_dumpvar27reset_for_next_ps_executionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
	return
}
func F__ZN14select_to_file16abort_result_setEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if int32(0) <= v2 {
		v7 = F_end_io_cache(m, l0+int32(40))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v11 = F_my_close(m, v9, int32(16))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
				return
			}
		}
	} else {
		return
	}
}
func F__ZN14select_to_file27reset_for_next_ps_executionEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if int32(0) <= v2 {
		v7 = F_end_io_cache(m, l0+int32(40))
		mBase = m.M
		v8 = m.ExcPending
		if v8 != 0 {
			return
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v11 = F_my_close(m, v9, int32(16))
			mBase = m.M
			v12 = m.ExcPending
			if v12 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = int64(0)
				v17 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v17)
				return
			}
		}
	} else {
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8))) = int64(0)
		v17 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 208, 1))) = uint8(v17)
		return
	}
}
func F__ZN14select_to_file8send_eofEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v6 int32
	_ = v6
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v40 int64
	_ = v40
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
	var v53 int64
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v78 int32
	_ = v78
	v2 = int32(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	if v6 < v2 {
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16248, 4)))
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
		if v28 == int32(5) {
			return int32(1)
		} else {
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
			if v33 != 0 {
			} else {
				v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10064, 8))) = v34
				v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10256, 8)))
				v37 = int64(0)
				if v37 < v34 {
					v40 = v34
				} else {
					v40 = v37
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10256, 8))) = v36 + v40
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7536, 4)))
				if v43 != 0 {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 564, 1))))
					if v44 != 0 {
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
						switch v48 - int32(3) {
						case 0:
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 60, 4)))
							v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v53 + v34
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v52 + v56
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
							v78 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
						default:
							v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v60
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v34
							v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 564, 1))))
							if v65 != 0 {
								v66 = int32(3)
							} else {
								v66 = int32(1)
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4))) = v66
							if v65 == int32(0) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 560, 4))) = int32(3)
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
							v78 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
						case 2, 3:
						}
					}
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
					switch v48 - int32(3) {
					case 0:
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 60, 4)))
						v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v53 + v34
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v52 + v56
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
						v78 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
					default:
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v60
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v34
						v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 564, 1))))
						if v65 != 0 {
							v66 = int32(3)
						} else {
							v66 = int32(1)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4))) = v66
						if v65 == int32(0) {
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 560, 4))) = int32(3)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
						v78 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
					case 2, 3:
					}
				}
			}
			return v2
		}
	} else {
		v11 = F_end_io_cache(m, l0+int32(40))
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			v17 = F_my_close(m, v15, int32(16))
			mBase = m.M
			v18 = m.ExcPending
			if v18 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = int32(-1)
				if v17 == int32(0) {
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16248, 4)))
					v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
					if v28 == int32(5) {
						return int32(1)
					} else {
						v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 1))))
						if v33 != 0 {
						} else {
							v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10064, 8))) = v34
							v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10256, 8)))
							v37 = int64(0)
							if v37 < v34 {
								v40 = v34
							} else {
								v40 = v37
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 10256, 8))) = v36 + v40
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 7536, 4)))
							if v43 != 0 {
								v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 564, 1))))
								if v44 != 0 {
								} else {
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
									switch v48 - int32(3) {
									case 0:
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 60, 4)))
										v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v53 + v34
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v52 + v56
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
										v78 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
									default:
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v60
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v34
										v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 564, 1))))
										if v65 != 0 {
											v66 = int32(3)
										} else {
											v66 = int32(1)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4))) = v66
										if v65 == int32(0) {
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 560, 4))) = int32(3)
										}
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
										v78 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
									case 2, 3:
									}
								}
							} else {
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4)))
								switch v48 - int32(3) {
								case 0:
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 60, 4)))
									v53 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v53 + v34
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v52 + v56
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
									v78 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
								default:
									v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 688, 4)))
									v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 60, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 552, 4))) = v60
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 536, 8))) = v34
									v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 564, 1))))
									if v65 != 0 {
										v66 = int32(3)
									} else {
										v66 = int32(1)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 556, 4))) = v66
									if v65 == int32(0) {
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 560, 4))) = int32(3)
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 544, 8))) = int64(0)
									v78 = int32(0)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(18))), 0, 1))) = uint8(v78)
								case 2, 3:
								}
							}
						}
						return v2
					}
				} else {
					return int32(1)
				}
			}
		}
	}
}
