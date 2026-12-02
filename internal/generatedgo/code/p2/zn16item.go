package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"math"
	"unsafe"
)

func F__ZN16Item_assoc_array7get_keyEP6Stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v6 != 0 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
		if l2 != 0 {
			v11 = int32(0)
		} else {
			v11 = v6 - int32(1)
		}
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v11<<(uint(int32(2))%32))), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 56, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 52, 4)))
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
		v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))))
		if v20 == int32(1) {
			v23 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 1))) = uint8(v23)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
			F_my_free(m, v25)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v16
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v17
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
				return base.B2i32(v6 == int32(0))
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v19
			return base.B2i32(v6 == int32(0))
		}
	} else {
		return base.B2i32(v6 == int32(0))
	}
}
func F__ZN16Item_func_bit_or18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	v6 = base.AtomicLoad32_8u(m, int32(27458928), int32(0))
	if v6&int32(1) != 0 {
		v21 = base.AtomicLoad32_8u(m, int32(27458932), int32(0))
		if v21&int32(1) != 0 {
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
			v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
			v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
				v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v40 == int32(2) {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
						v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
						mBase = m.M
						v50 = m.ExcPending
						if v50 != 0 {
							return int32(0)
						} else {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
							v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								if v53 == int32(2) {
									v60 = int32(18549672)
								} else {
									v60 = int32(18549676)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
								v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									return v65
								}
							}
						}
					} else {
						v60 = int32(18549676)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
						v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
						v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
						v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
						mBase = m.M
						v66 = m.ExcPending
						if v66 != 0 {
							return int32(0)
						} else {
							return v65
						}
					}
				}
			}
		} else {
			v25 = F___cxa_guard_acquire(m, int32(27458932))
			mBase = m.M
			v26 = m.ExcPending
			if v26 != 0 {
				return int32(0)
			} else {
				if v25 == int32(0) {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
					v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40 == int32(2) {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
								v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										if v53 == int32(2) {
											v60 = int32(18549672)
										} else {
											v60 = int32(18549676)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
										v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											return v65
										}
									}
								}
							} else {
								v60 = int32(18549676)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
								v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									return v65
								}
							}
						}
					}
				} else {
					F___cxa_guard_release(m, int32(27458932))
					mBase = m.M
					v31 = m.ExcPending
					if v31 != 0 {
						return int32(0)
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
						v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
							v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								if v40 == int32(2) {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
									v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
										v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											return int32(0)
										} else {
											if v53 == int32(2) {
												v60 = int32(18549672)
											} else {
												v60 = int32(18549676)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
											v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												return int32(0)
											} else {
												return v65
											}
										}
									}
								} else {
									v60 = int32(18549676)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
									v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										return v65
									}
								}
							}
						}
					}
				}
			}
		}
	} else {
		v10 = F___cxa_guard_acquire(m, int32(27458928))
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			if v10 == int32(0) {
				v21 = base.AtomicLoad32_8u(m, int32(27458932), int32(0))
				if v21&int32(1) != 0 {
					v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
					v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
					v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
					v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
						v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
						mBase = m.M
						v41 = m.ExcPending
						if v41 != 0 {
							return int32(0)
						} else {
							if v40 == int32(2) {
								v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
								v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
								mBase = m.M
								v50 = m.ExcPending
								if v50 != 0 {
									return int32(0)
								} else {
									v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
									v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
									v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										return int32(0)
									} else {
										if v53 == int32(2) {
											v60 = int32(18549672)
										} else {
											v60 = int32(18549676)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
										v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											return v65
										}
									}
								}
							} else {
								v60 = int32(18549676)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
								v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
								v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
								v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
								mBase = m.M
								v66 = m.ExcPending
								if v66 != 0 {
									return int32(0)
								} else {
									return v65
								}
							}
						}
					}
				} else {
					v25 = F___cxa_guard_acquire(m, int32(27458932))
					mBase = m.M
					v26 = m.ExcPending
					if v26 != 0 {
						return int32(0)
					} else {
						if v25 == int32(0) {
							v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
							v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
							v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
							v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
							mBase = m.M
							v37 = m.ExcPending
							if v37 != 0 {
								return int32(0)
							} else {
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
								v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return int32(0)
								} else {
									if v40 == int32(2) {
										v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
										v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
										v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
										mBase = m.M
										v50 = m.ExcPending
										if v50 != 0 {
											return int32(0)
										} else {
											v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
											v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
											mBase = m.M
											v54 = m.ExcPending
											if v54 != 0 {
												return int32(0)
											} else {
												if v53 == int32(2) {
													v60 = int32(18549672)
												} else {
													v60 = int32(18549676)
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
												v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
												mBase = m.M
												v66 = m.ExcPending
												if v66 != 0 {
													return int32(0)
												} else {
													return v65
												}
											}
										}
									} else {
										v60 = int32(18549676)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
										v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
										v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
										v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											return int32(0)
										} else {
											return v65
										}
									}
								}
							}
						} else {
							F___cxa_guard_release(m, int32(27458932))
							mBase = m.M
							v31 = m.ExcPending
							if v31 != 0 {
								return int32(0)
							} else {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
								v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
									v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										if v40 == int32(2) {
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
											v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
												v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
												mBase = m.M
												v54 = m.ExcPending
												if v54 != 0 {
													return int32(0)
												} else {
													if v53 == int32(2) {
														v60 = int32(18549672)
													} else {
														v60 = int32(18549676)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
													v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
													mBase = m.M
													v66 = m.ExcPending
													if v66 != 0 {
														return int32(0)
													} else {
														return v65
													}
												}
											}
										} else {
											v60 = int32(18549676)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
											v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												return int32(0)
											} else {
												return v65
											}
										}
									}
								}
							}
						}
					}
				}
			} else {
				F___cxa_guard_release(m, int32(27458928))
				mBase = m.M
				v18 = m.ExcPending
				if v18 != 0 {
					return int32(0)
				} else {
					v21 = base.AtomicLoad32_8u(m, int32(27458932), int32(0))
					if v21&int32(1) != 0 {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
						v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
						v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
							v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
							mBase = m.M
							v41 = m.ExcPending
							if v41 != 0 {
								return int32(0)
							} else {
								if v40 == int32(2) {
									v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
									v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
									v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
									mBase = m.M
									v50 = m.ExcPending
									if v50 != 0 {
										return int32(0)
									} else {
										v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
										v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
										v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
										mBase = m.M
										v54 = m.ExcPending
										if v54 != 0 {
											return int32(0)
										} else {
											if v53 == int32(2) {
												v60 = int32(18549672)
											} else {
												v60 = int32(18549676)
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
											v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												return int32(0)
											} else {
												return v65
											}
										}
									}
								} else {
									v60 = int32(18549676)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
									v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
									v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
									v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
									mBase = m.M
									v66 = m.ExcPending
									if v66 != 0 {
										return int32(0)
									} else {
										return v65
									}
								}
							}
						}
					} else {
						v25 = F___cxa_guard_acquire(m, int32(27458932))
						mBase = m.M
						v26 = m.ExcPending
						if v26 != 0 {
							return int32(0)
						} else {
							if v25 == int32(0) {
								v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
								v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
								v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
								v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
								v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
								mBase = m.M
								v37 = m.ExcPending
								if v37 != 0 {
									return int32(0)
								} else {
									v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
									v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
									v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
									mBase = m.M
									v41 = m.ExcPending
									if v41 != 0 {
										return int32(0)
									} else {
										if v40 == int32(2) {
											v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
											v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
											v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
											v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
											mBase = m.M
											v50 = m.ExcPending
											if v50 != 0 {
												return int32(0)
											} else {
												v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
												v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
												v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
												mBase = m.M
												v54 = m.ExcPending
												if v54 != 0 {
													return int32(0)
												} else {
													if v53 == int32(2) {
														v60 = int32(18549672)
													} else {
														v60 = int32(18549676)
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
													v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
													v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
													v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
													mBase = m.M
													v66 = m.ExcPending
													if v66 != 0 {
														return int32(0)
													} else {
														return v65
													}
												}
											}
										} else {
											v60 = int32(18549676)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
											v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
											v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
											v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												return int32(0)
											} else {
												return v65
											}
										}
									}
								}
							} else {
								F___cxa_guard_release(m, int32(27458932))
								mBase = m.M
								v31 = m.ExcPending
								if v31 != 0 {
									return int32(0)
								} else {
									v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
									v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
									v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 0, 4)))
									v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 92, 4)))
									v36 = m.T0[v35].(func(*base.Module, int32) int32)(m, v33)
									mBase = m.M
									v37 = m.ExcPending
									if v37 != 0 {
										return int32(0)
									} else {
										v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
										v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 56, 4)))
										v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v36)
										mBase = m.M
										v41 = m.ExcPending
										if v41 != 0 {
											return int32(0)
										} else {
											if v40 == int32(2) {
												v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
												v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 4, 4)))
												v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
												v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 92, 4)))
												v49 = m.T0[v48].(func(*base.Module, int32) int32)(m, v46)
												mBase = m.M
												v50 = m.ExcPending
												if v50 != 0 {
													return int32(0)
												} else {
													v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
													v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 56, 4)))
													v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v49)
													mBase = m.M
													v54 = m.ExcPending
													if v54 != 0 {
														return int32(0)
													} else {
														if v53 == int32(2) {
															v60 = int32(18549672)
														} else {
															v60 = int32(18549676)
														}
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
														v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
														v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
														v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
														mBase = m.M
														v66 = m.ExcPending
														if v66 != 0 {
															return int32(0)
														} else {
															return v65
														}
													}
												}
											} else {
												v60 = int32(18549676)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4))) = v60
												v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 4)))
												v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v63)), 44, 4)))
												v65 = m.T0[v64].(func(*base.Module, int32, int32) int32)(m, v60, l0)
												mBase = m.M
												v66 = m.ExcPending
												if v66 != 0 {
													return int32(0)
												} else {
													return v65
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
func F__ZN16Item_func_buffer11Transporter16add_point_bufferEdd(m *base.Module, l0 int32, l1 float64, l2 float64) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 float64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 float64
	_ = v45
	var v46 float64
	_ = v46
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v65 float64
	_ = v65
	var v66 float64
	_ = v66
	var v68 float64
	_ = v68
	var v69 int32
	_ = v69
	var v73 float64
	_ = v73
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v105 float64
	_ = v105
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 float64
	_ = v109
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v127 int32
	_ = v127
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(32)
	m.G0 = v16
	v18 = int32(1)
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v19 + v18
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v4
	v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 20, 8))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = int32(16841840)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16841852, 0, 4)))
	v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(32)
	return v127
L2:
	;
	return int32(0)
L3:
	;
	if v33 != 0 {
		v127 = v18
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 20, 4)))
	v39 = m.T0[v38].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v40 = m.ExcPending
	if v40 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v39 != 0 {
		v127 = v18
		goto L1
	} else {
		goto L6
	}
L6:
	;
	v41 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v43 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v16, base.F64_sub(l1, v41), l2)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L2
	} else {
		goto L7
	}
L7:
	;
	if v43 != 0 {
		v127 = v18
		goto L1
	} else {
		goto L8
	}
L8:
	;
	v45 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v46 = base.F64_neg(v45)
	v54 = v18
	v55 = int32(63)
	v56 = int32(16435832)
	v57 = int32(16436328)
	goto L9
L9:
	;
	if base.Ui32(v54) <= base.Ui32(int32(32)) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	v104 = int32(1)
	if v85 != 0 {
		v127 = v104
		goto L1
	} else {
		goto L20
	}
L11:
	;
	v73 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69<<(uint(int32(3))%32))), 16436080, 8)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 28, 4)))
	v85 = m.T0[v84].(func(*base.Module, int32, float64, float64) int32)(m, v16, base.F64_add(l1, base.F64_add(base.F64_mul(v46, v68), base.F64_mul(v73, math.Float64frombits(uint64(0x8000000000000000))))), base.F64_add(l2, base.F64_add(base.F64_mul(v46, v73), base.F64_mul(v68, float64(0)))))
	mBase = m.M
	v86 = m.ExcPending
	if v86 != 0 {
		goto L2
	} else {
		goto L15
	}
L12:
	;
	v65 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 8)))
	v68 = v65
	v69 = v54
	goto L11
L13:
	;
	goto L14
L14:
	;
	v66 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 8)))
	v68 = base.F64_neg(v66)
	v69 = v55
	goto L11
L15:
	;
	if v85 == int32(0) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v89 = int32(8)
	v93 = int32(1)
	if v55 != int32(2) {
		v54 = v54 + v93
		v55 = v55 - v93
		v56 = v56 + v89
		v57 = v57 - v89
		goto L9
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	goto L10
L19:
	;
	goto L18
L20:
	;
	v105 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v107 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v16, base.F64_add(l1, v105), l2)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	if v107 != 0 {
		v127 = v104
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v109 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
	v111 = F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd(m, v16, l1, l2, v109, float64(0))
	mBase = m.M
	v112 = m.ExcPending
	if v112 != 0 {
		goto L2
	} else {
		goto L23
	}
L23:
	;
	if v111 != 0 {
		v127 = v104
		goto L1
	} else {
		goto L24
	}
L24:
	;
	v113 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 24, 4)))
	v115 = m.T0[v114].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L2
	} else {
		goto L25
	}
L25:
	;
	if v115 != 0 {
		v127 = v104
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v117 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v117)), 16, 4)))
	v119 = m.T0[v118].(func(*base.Module, int32) int32)(m, v16)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L2
	} else {
		goto L27
	}
L27:
	;
	v127 = base.B2i32(v119 != int32(0))
	goto L1
}
func F__ZN16Item_func_buffer11Transporter8completeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 float64
	_ = v10
	var v11 float64
	_ = v11
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int64
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 float64
	_ = v49
	var v50 float64
	_ = v50
	var v51 float64
	_ = v51
	var v52 float64
	_ = v52
	var v53 float64
	_ = v53
	var v54 float64
	_ = v54
	var v55 float64
	_ = v55
	var v65 float64
	_ = v65
	var v66 float64
	_ = v66
	var v69 int32
	_ = v69
	var v70 float64
	_ = v70
	var v71 int64
	_ = v71
	var v73 int64
	_ = v73
	var v76 float64
	_ = v76
	var v79 int64
	_ = v79
	var v81 int64
	_ = v81
	var v92 float64
	_ = v92
	var v100 float64
	_ = v100
	var v105 float64
	_ = v105
	var v106 float64
	_ = v106
	var v107 float64
	_ = v107
	var v108 float64
	_ = v108
	var v109 float64
	_ = v109
	var v110 float64
	_ = v110
	var v111 float64
	_ = v111
	var v113 float64
	_ = v113
	var v114 float64
	_ = v114
	var v123 float64
	_ = v123
	var v125 float64
	_ = v125
	var v126 float64
	_ = v126
	var v147 float64
	_ = v147
	var v156 float64
	_ = v156
	var v157 float64
	_ = v157
	var v158 float64
	_ = v158
	var v161 float64
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v165 float64
	_ = v165
	var v167 float64
	_ = v167
	var v169 int32
	_ = v169
	var v170 int32
	_ = v170
	var v171 float64
	_ = v171
	var v173 float64
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 float64
	_ = v177
	var v178 float64
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 float64
	_ = v183
	var v185 float64
	_ = v185
	var v187 int32
	_ = v187
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v201 int32
	_ = v201
	var v209 float64
	_ = v209
	var v210 float64
	_ = v210
	var v212 float64
	_ = v212
	var v213 float64
	_ = v213
	var v214 float64
	_ = v214
	var v216 float64
	_ = v216
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223, v223__h uint64
	_, _ = v223, v223__h
	var v227, v227__h uint64
	_, _ = v227, v227__h
	var v231 float64
	_ = v231
	var v232 float64
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v240 int32
	_ = v240
	var v241 float64
	_ = v241
	var v242 float64
	_ = v242
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v257 int32
	_ = v257
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	switch v9 {
	case 0:
		v257 = int32(0)
		return v257
	case 1:
		v10 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
		v11 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
		v12 = F__ZN16Item_func_buffer11Transporter16add_point_bufferEdd(m, l0, v10, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			if v12 == int32(0) {
				v257 = int32(0)
				return v257
			} else {
				return int32(1)
			}
		}
	case 2:
		v240 = int32(1)
		v241 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
		v242 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
		v244 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, v241, v242, v240)
		mBase = m.M
		v245 = m.ExcPending
		if v245 != 0 {
			return int32(0)
		} else {
			if v244 != 0 {
				v257 = v240
			} else {
				v257 = int32(0)
			}
			return v257
		}
	default:
		v20 = int32(1)
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		if v21 == v20 {
			v24 = m.G0
			v26 = v24 - int32(32)
			m.G0 = v26
			v28 = int32(1)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4))) = v29 + v28
			v33 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 16, 4))) = v33
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 28, 4))) = v33
			v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 20, 8))) = v37
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16841840)
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16841852, 0, 4)))
			v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, v26)
			mBase = m.M
			v44 = m.ExcPending
			if v44 != 0 {
				return int32(0)
			} else {
				if v43 != 0 {
					v201 = v28
					m.G0 = v26 + int32(32)
					if v201 == int32(0) {
						v257 = int32(0)
					} else {
						v257 = v20
					}
					return v257
				} else {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v26)
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						if v47 != 0 {
							v201 = v28
							m.G0 = v26 + int32(32)
							if v201 == int32(0) {
								v257 = int32(0)
							} else {
								v257 = v20
							}
							return v257
						} else {
							v49 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
							v50 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
							v51 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
							v52 = base.F64_sub(v50, v51)
							v53 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 8)))
							v54 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
							v55 = base.F64_sub(v49, v54)
							v65 = base.F64_abs(v55)
							v66 = base.F64_abs(v52)
							v69 = base.B2i32(base.Ui64(base.I64_reinterpret_f64(v65)) < base.Ui64(base.I64_reinterpret_f64(v66)))
							if base.Ui64(base.I64_reinterpret_f64(v65)) < base.Ui64(base.I64_reinterpret_f64(v66)) {
								v70 = v65
							} else {
								v70 = v66
							}
							v71 = base.I64_reinterpret_f64(v70)
							v73 = int64(base.Ui64(v71) >> (uint(int64(52)) % 64))
							if v73 != int64(2047) {
								if base.Ui64(base.I64_reinterpret_f64(v65)) < base.Ui64(base.I64_reinterpret_f64(v66)) {
									v76 = v66
								} else {
									v76 = v65
								}
								if v71 == int64(0) {
									v156 = v76
								} else {
									v79 = base.I64_reinterpret_f64(v76)
									v81 = int64(base.Ui64(v79) >> (uint(int64(52)) % 64))
									if v81 == int64(2047) {
										v156 = v76
									} else {
										if int32(65) <= base.I32_wrap_i64(v81)-base.I32_wrap_i64(v73) {
											v156 = base.F64_add(v65, v66)
										} else {
											if base.Ui64(int64(6908521828386340864)) <= base.Ui64(v79) {
												v92 = float64(1.90109156629516e-211)
												v105 = base.F64_mul(v76, v92)
												v106 = base.F64_mul(v70, v92)
												v107 = float64(5.260135901548374e+210)
											} else {
												if base.Ui64(int64(2580562586483294207)) < base.Ui64(v71) {
													v105 = v76
													v106 = v70
													v107 = float64(1)
												} else {
													v100 = float64(5.260135901548374e+210)
													v105 = base.F64_mul(v76, v100)
													v106 = base.F64_mul(v70, v100)
													v107 = float64(1.90109156629516e-211)
												}
											}
											v108 = base.F64_mul(v105, v105)
											v109 = base.F64_mul(v106, v106)
											v110 = float64(1.34217729e+08)
											v111 = base.F64_mul(v106, v110)
											v113 = base.F64_add(v111, base.F64_sub(v106, v111))
											v114 = base.F64_sub(v106, v113)
											v123 = base.F64_mul(v105, v110)
											v125 = base.F64_add(v123, base.F64_sub(v105, v123))
											v126 = base.F64_sub(v105, v125)
											v147 = base.F64_mul(v107, base.F64_sqrt(base.F64_add(v108, base.F64_add(v109, base.F64_add(base.F64_add(base.F64_mul(v114, v114), base.F64_add(base.F64_mul(base.F64_add(v113, v113), v114), base.F64_sub(base.F64_mul(v113, v113), v109))), base.F64_add(base.F64_mul(v126, v126), base.F64_add(base.F64_mul(base.F64_add(v125, v125), v126), base.F64_sub(base.F64_mul(v125, v125), v108))))))))
											v156 = v147
										}
									}
								}
							} else {
								v147 = v70
								v156 = v147
							}
							v157 = base.F64_div(v53, v156)
							v158 = base.F64_mul(v52, v157)
							v161 = base.F64_mul(v157, base.F64_neg(v55))
							v163 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v26, base.F64_add(v49, v158), base.F64_add(v50, v161))
							mBase = m.M
							v164 = m.ExcPending
							if v164 != 0 {
								return int32(0)
							} else {
								if v163 != 0 {
									v201 = v28
									m.G0 = v26 + int32(32)
									if v201 == int32(0) {
										v257 = int32(0)
									} else {
										v257 = v20
									}
									return v257
								} else {
									v165 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 8)))
									v167 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 8)))
									v169 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v26, base.F64_sub(v165, v158), base.F64_sub(v167, v161))
									mBase = m.M
									v170 = m.ExcPending
									if v170 != 0 {
										return int32(0)
									} else {
										if v169 != 0 {
											v201 = v28
											m.G0 = v26 + int32(32)
											if v201 == int32(0) {
												v257 = int32(0)
											} else {
												v257 = v20
											}
											return v257
										} else {
											v171 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
											v173 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
											v175 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v26, base.F64_sub(v171, v158), base.F64_sub(v173, v161))
											mBase = m.M
											v176 = m.ExcPending
											if v176 != 0 {
												return int32(0)
											} else {
												if v175 != 0 {
													v201 = v28
													m.G0 = v26 + int32(32)
													if v201 == int32(0) {
														v257 = int32(0)
													} else {
														v257 = v20
													}
													return v257
												} else {
													v177 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
													v178 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
													v181 = F__ZL16fill_half_circleP23Gcalc_shape_transporterdddd(m, v26, v177, v178, base.F64_neg(v158), base.F64_neg(v161))
													mBase = m.M
													v182 = m.ExcPending
													if v182 != 0 {
														return int32(0)
													} else {
														if v181 != 0 {
															v201 = v28
															m.G0 = v26 + int32(32)
															if v201 == int32(0) {
																v257 = int32(0)
															} else {
																v257 = v20
															}
															return v257
														} else {
															v183 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
															v185 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
															v187 = F__ZN27Gcalc_operation_transporter9add_pointEdd(m, v26, base.F64_add(v158, v183), base.F64_add(v161, v185))
															mBase = m.M
															v188 = m.ExcPending
															if v188 != 0 {
																return int32(0)
															} else {
																if v187 != 0 {
																	v201 = v28
																	m.G0 = v26 + int32(32)
																	if v201 == int32(0) {
																		v257 = int32(0)
																	} else {
																		v257 = v20
																	}
																	return v257
																} else {
																	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
																	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v189)), 24, 4)))
																	v191 = m.T0[v190].(func(*base.Module, int32) int32)(m, v26)
																	mBase = m.M
																	v192 = m.ExcPending
																	if v192 != 0 {
																		return int32(0)
																	} else {
																		if v191 != 0 {
																			v201 = v28
																			m.G0 = v26 + int32(32)
																			if v201 == int32(0) {
																				v257 = int32(0)
																			} else {
																				v257 = v20
																			}
																			return v257
																		} else {
																			v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
																			v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v193)), 16, 4)))
																			v195 = m.T0[v194].(func(*base.Module, int32) int32)(m, v26)
																			mBase = m.M
																			v196 = m.ExcPending
																			if v196 != 0 {
																				return int32(0)
																			} else {
																				v201 = base.B2i32(v195 != int32(0))
																				m.G0 = v26 + int32(32)
																				if v201 == int32(0) {
																					v257 = int32(0)
																				} else {
																					v257 = v20
																				}
																				return v257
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
						}
					}
				}
			}
		} else {
			v209 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 8)))
			v210 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 8)))
			if base.F64_ne(v209, v210) != 0 {
				v212 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
				v216 = v212
				v218 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, v209, v216, int32(0))
				mBase = m.M
				v219 = m.ExcPending
				if v219 != 0 {
					return int32(0)
				} else {
					if v218 != 0 {
						return int32(1)
					} else {
						v222 = int32(64)
						v223, v223__h, v227, v227__h = base.Simd_p_fx420(m, l0, v222)
						v231 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
						v232 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
						v234 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, v231, v232, int32(0))
						mBase = m.M
						v235 = m.ExcPending
						if v235 != 0 {
							return int32(0)
						} else {
							if v234 == int32(0) {
								v257 = int32(0)
								return v257
							} else {
								return int32(1)
							}
						}
					}
				}
			} else {
				v213 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 8)))
				v214 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 72, 8)))
				if base.F64_eq(v213, v214) != 0 {
					v231 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
					v232 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
					v234 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, v231, v232, int32(0))
					mBase = m.M
					v235 = m.ExcPending
					if v235 != 0 {
						return int32(0)
					} else {
						if v234 == int32(0) {
							v257 = int32(0)
							return v257
						} else {
							return int32(1)
						}
					}
				} else {
					v216 = v213
					v218 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, v209, v216, int32(0))
					mBase = m.M
					v219 = m.ExcPending
					if v219 != 0 {
						return int32(0)
					} else {
						if v218 != 0 {
							return int32(1)
						} else {
							v222 = int32(64)
							v223, v223__h, v227, v227__h = base.Simd_p_fx420(m, l0, v222)
							v231 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 8)))
							v232 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
							v234 = F__ZN16Item_func_buffer11Transporter15add_edge_bufferEddbb(m, l0, v231, v232, int32(0))
							mBase = m.M
							v235 = m.ExcPending
							if v235 != 0 {
								return int32(0)
							} else {
								if v234 == int32(0) {
									v257 = int32(0)
									return v257
								} else {
									return int32(1)
								}
							}
						}
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_concat18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int64
	_ = v3
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int64
	_ = v85
	var v89 int32
	_ = v89
	var v95 int64
	_ = v95
	var v96 int32
	_ = v96
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v118 int64
	_ = v118
	var v129 int32
	_ = v129
	var v130 int64
	_ = v130
	var v131 int64
	_ = v131
	var v134 int32
	_ = v134
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	v3 = int64(0)
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 860, 4)))
	m.T0[v23].(func(*base.Module, int32, int32))(m, v16+int32(8), l0)
	mBase = m.M
	v27 = m.ExcPending
	if v27 != 0 {
		return int32(0)
	} else {
		v28 = int32(1)
		v32 = l0 + int32(12)
		v37 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v32, v16+int32(8), v19, v18, int32(11), v28)
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			if v37 != 0 {
				v147 = v28
				m.G0 = v16 + int32(16)
				return v147
			} else {
				v43 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v32, v16+int32(8), v19, v18, int32(1), int32(0))
				mBase = m.M
				v44 = m.ExcPending
				if v44 != 0 {
					return int32(0)
				} else {
					if v43 != 0 {
						v147 = v28
					} else {
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 96, 4)))
						if v45 == int32(0) {
							v118 = v3
						} else {
							v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
							if v45 == int32(1) {
								v95 = v3
								v96 = int32(0)
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v96<<(uint(int32(2))%32))), 0, 4)))
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
								v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
								v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 88, 4)))
								v113 = base.I32_div_u_s(v110, v112)
								v118 = v95 + base.I64_extend_i32_u(v113)
							} else {
								v58 = v48
								v59 = v3
								v60 = int32(0)
								for {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4)))
									v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 12, 4)))
									v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 88, 4)))
									v74 = base.I32_div_u_s(v71, v73)
									v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+int32(4))), 0, 4)))
									v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 4, 4)))
									v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 12, 4)))
									v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 88, 4)))
									v83 = base.I32_div_u_s(v80, v82)
									v85 = v59 + base.I64_extend_i32_u(v74) + base.I64_extend_i32_u(v83)
									v89 = v60 + int32(2)
									if v45&int32(-2) != v89 {
										v58 = v58 + int32(8)
										v59 = v85
										v60 = v89
										continue
									} else {
										break
									}
									break
								}
								if v45&int32(1) == int32(0) {
									v118 = v85
								} else {
									v95 = v85
									v96 = v89
									v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v96<<(uint(int32(2))%32))), 0, 4)))
									v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
									v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 12, 4)))
									v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 88, 4)))
									v113 = base.I32_div_u_s(v110, v112)
									v118 = v95 + base.I64_extend_i32_u(v113)
								}
							}
						}
						v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
						v130 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 88, 4))))
						v131 = v118 * v130
						if base.Ui64(int64(16777216)) <= base.Ui64(v131) {
							v134 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
							v136 = v134 | int32(1)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v136)
							v140 = int32(16777216)
						} else {
							v140 = base.I32_wrap_i64(v131)
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(4))), 0, 4))) = v140
						v147 = int32(0)
					}
					m.G0 = v16 + int32(16)
					return v147
				}
			}
		}
	}
}
func F__ZN16Item_func_ifnull10decimal_opEP10my_decimal(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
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
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 168, 4)))
	v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, v7, l1)
	mBase = m.M
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4)))
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 74, 1))))
		if v16 == int32(1) {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 168, 4)))
			v23 = m.T0[v22].(func(*base.Module, int32, int32) int32)(m, v20, l1)
			mBase = m.M
			v24 = m.ExcPending
			if v24 != 0 {
				return int32(0)
			} else {
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
				v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 74, 1))))
				if v27 != 0 {
					v28 = int32(0)
				} else {
					v28 = v23
				}
				v29 = v28
				v30 = v27
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
				return v29
			}
		} else {
			v29 = v10
			v30 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v30)
			return v29
		}
	}
}
func F__ZN16Item_func_ifnull6ref_opEP3THD(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 176, 4)))
	m.T0[v13].(func(*base.Module, int32, int32, int32))(m, v8, v11, l2)
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		return
	} else {
		v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
		if v16 == int32(0) {
			v19 = int32(0)
			base.Simd_p_fx0(m, v8, l0)
			m.G0 = v8 + int32(16)
			return
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 4, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 176, 4)))
			m.T0[v26].(func(*base.Module, int32, int32, int32))(m, l0, v24, l2)
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return
			} else {
				m.G0 = v8 + int32(16)
				return
			}
		}
	}
}
func F__ZN16Item_func_insertD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v37 int32
	_ = v37
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16544208)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v24 == int32(1) {
				v27 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v29)
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v37 = m.ExcPending
					if v37 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v24 == int32(1) {
			v27 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v27)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v29)
			mBase = m.M
			v31 = m.ExcPending
			if v31 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	}
}
func F__ZN16Item_func_isnull18update_used_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int64
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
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
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 300, 4)))
	m.T0[v7].(func(*base.Module, int32))(m, v5)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 236, 4)))
		v14 = m.T0[v13].(func(*base.Module, int32) int64)(m, v11)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return
		} else {
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v14
			v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 284, 4)))
			v21 = m.T0[v20].(func(*base.Module, int32) int32)(m, v18)
			mBase = m.M
			v22 = m.ExcPending
			if v22 != 0 {
				return
			} else {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v21)
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 68, 2))))
				if v26&int32(1) != 0 {
					return
				} else {
					v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 396, 4)))
					v31 = m.T0[v30].(func(*base.Module, int32) int32)(m, v25)
					mBase = m.M
					v32 = m.ExcPending
					if v32 != 0 {
						return
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
						v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 112, 4)))
						v35 = m.T0[v34].(func(*base.Module, int32) int32)(m, v31)
						mBase = m.M
						v36 = m.ExcPending
						if v36 != 0 {
							return
						} else {
							if v35 != 0 {
								v57 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v57)
								return
							} else {
								v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
								v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4)))
								v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 396, 4)))
								v40 = m.T0[v39].(func(*base.Module, int32) int32)(m, v37)
								mBase = m.M
								v41 = m.ExcPending
								if v41 != 0 {
									return
								} else {
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 152, 4)))
									v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 96, 1))))
									if v43&int32(1) == int32(0) {
										v57 = int32(1)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v57)
										return
									} else {
										v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
										v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 236, 4)))
										v50 = m.T0[v49].(func(*base.Module, int32) int32)(m, v42)
										mBase = m.M
										v51 = m.ExcPending
										if v51 != 0 {
											return
										} else {
											v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
											v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 88, 4)))
											v54 = m.T0[v53].(func(*base.Module, int32) int32)(m, v50)
											mBase = m.M
											v55 = m.ExcPending
											if v55 != 0 {
												return
											} else {
												if v54 != 0 {
												} else {
													v57 = int32(1)
													*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v57)
												}
												return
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
func F__ZN16Item_func_locate18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(11)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 860, 4)))
	m.T0[v18].(func(*base.Module, int32, int32))(m, v10+int32(8), l0)
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		v23 = int32(1)
		v27 = l0 + int32(176)
		v33 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v27, v10+int32(8), v14, int32(2), int32(23), v23)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			if v33 == int32(0) {
				v42 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v27, v10+int32(8), v14, int32(2), int32(1), int32(0))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v44 = v42
					m.G0 = v10 + int32(16)
					return v44
				}
			} else {
				v44 = v23
				m.G0 = v10 + int32(16)
				return v44
			}
		}
	}
}
func F__ZN16Item_func_minuteC2EP3THDP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v45 int32
	_ = v45
	v4 = int64(0)
	v5 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	v6 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 96, 4))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 80, 4))) = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 112, 1))) = uint8(v6)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 104, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 88, 4))) = l2
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 120, 8))) = v4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16360184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 84, 4))) = v5 + int32(88)
	v22 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))))
	v24 = v22 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 68, 2))) = uint16(v24)
	v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 70, 2))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16361128)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 70, 2))) = uint16(v26)
	v35 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 4))) = int32(16643592)
	v40 = v35 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(int64(32))%64))) != 0 {
		v45 = int32(-1)
	} else {
		v45 = base.I32_wrap_i64(v40)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = v45
	return v5
}
func F__ZN16Item_func_nullif7date_opEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58, v58__h uint64
	_, _ = v58, v58__h
	var v61 int32
	_ = v61
	var v62, v62__h uint64
	_, _ = v62, v62__h
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	v9 = m.G0
	v11 = v9 - int32(48)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 448, 4)))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 876, 4)))
		v16 = m.T0[v15].(func(*base.Module, int32) int32)(m, v13)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
			v22 = int32(1)
			v26 = l0 + v21>>(uint(v22)%32) + int32(144)
			if v21&v22 != 0 {
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v20)), 0, 4)))
				v32 = v31
			} else {
				v32 = v20
			}
			v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v26)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				return int32(0)
			} else {
				if v33 == int32(0) {
					v37 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
					v72 = v37
					m.G0 = v11 + int32(48)
					return v72
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
					v46 = F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m, v11+int32(12), l1, v43, l3&int32(58720285))
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
						v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = int32(-2)
							v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
							v56 = base.B2i32(v54 == v53)
							if v54 == v53 {
								v65 = v53
							} else {
								v57 = int32(16)
								v61 = int32(0)
								v58, v58__h, v62, v62__h = base.Simd_p_fx51(m, v46, v57, l2, v61)
								v65 = v51
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v65
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v54 == int32(-2)))
							v72 = v56
							m.G0 = v11 + int32(48)
							return v72
						}
					}
				}
			}
		}
	} else {
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 164, 4)))
		v22 = int32(1)
		v26 = l0 + v21>>(uint(v22)%32) + int32(144)
		if v21&v22 != 0 {
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v20)), 0, 4)))
			v32 = v31
		} else {
			v32 = v20
		}
		v33 = m.T0[v32].(func(*base.Module, int32) int32)(m, v26)
		mBase = m.M
		v34 = m.ExcPending
		if v34 != 0 {
			return int32(0)
		} else {
			if v33 == int32(0) {
				v37 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v37)
				v72 = v37
				m.G0 = v11 + int32(48)
				return v72
			} else {
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 8, 4)))
				v46 = F__ZN22Datetime_from_temporalC2EP3THDP4Item16date_conv_mode_t(m, v11+int32(12), l1, v43, l3&int32(58720285))
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					return int32(0)
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
					v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 0, 4)))
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 64, 4)))
					v51 = m.T0[v50].(func(*base.Module, int32) int32)(m, v48)
					mBase = m.M
					v52 = m.ExcPending
					if v52 != 0 {
						return int32(0)
					} else {
						v53 = int32(-2)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 32, 4)))
						v56 = base.B2i32(v54 == v53)
						if v54 == v53 {
							v65 = v53
						} else {
							v57 = int32(16)
							v61 = int32(0)
							v58, v58__h, v62, v62__h = base.Simd_p_fx51(m, v46, v57, l2, v61)
							v65 = v51
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = v65
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(base.B2i32(v54 == int32(-2)))
						v72 = v56
						m.G0 = v11 + int32(48)
						return v72
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_repeat18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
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
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v70 int64
	_ = v70
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v73 int64
	_ = v73
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v105 int32
	_ = v105
	v4 = int64(0)
	v11 = m.G0
	v13 = v11 - int32(16)
	m.G0 = v13
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 860, 4)))
	m.T0[v19].(func(*base.Module, int32, int32))(m, v13+int32(8), l0)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v24 = int32(1)
		v26 = l0 + int32(4)
		v28 = l0 + int32(12)
		v34 = F__ZN19Type_std_attributes19agg_item_collationsER11DTCollationRK25st_mysql_const_lex_stringPP4Itemjji(m, v28, v13+int32(8), v15, v24, int32(11), v24)
		mBase = m.M
		v35 = m.ExcPending
		if v35 != 0 {
			return int32(0)
		} else {
			if v34 != 0 {
				v105 = v24
				m.G0 = v13 + int32(16)
				return v105
			} else {
				v38 = int32(1)
				v41 = F__ZN19Type_std_attributes22agg_item_set_converterERK11DTCollationRK25st_mysql_const_lex_stringPP4ItemjjiPKNS_15Single_coll_errE(m, v28, v13+int32(8), v15, v38, v38, int32(0))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 != 0 {
						v105 = v24
						m.G0 = v13 + int32(16)
						return v105
					} else {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
						v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 284, 4)))
						v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, v44)
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							if v47 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
								v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
								v96 = v94 | int32(1)
								*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v96)
								v105 = int32(0)
								m.G0 = v13 + int32(16)
								return v105
							} else {
								v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 4)))
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 800, 4)))
								v53 = m.T0[v52].(func(*base.Module, int32) int32)(m, v44)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									return int32(0)
								} else {
									if v53 != 0 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(16777216)
										v94 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
										v96 = v94 | int32(1)
										*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v96)
										v105 = int32(0)
										m.G0 = v13 + int32(16)
										return v105
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
										v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 4, 4)))
										v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
										v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 132, 4)))
										v59 = m.T0[v58].(func(*base.Module, int32) int64)(m, v56)
										mBase = m.M
										v60 = m.ExcPending
										if v60 != 0 {
											return int32(0)
										} else {
											v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 74, 1))))
											if v61 != 0 {
												v71 = v4
											} else {
												if v59 < int64(0) {
													v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10, 1))))
													if v64 != int32(1) {
														v71 = v4
													} else {
														v67 = int64(2147483647)
														if base.Ui64(v67) <= base.Ui64(v59) {
															v70 = v67
														} else {
															v70 = v59
														}
														v71 = v70
													}
												} else {
													v67 = int64(2147483647)
													if base.Ui64(v67) <= base.Ui64(v59) {
														v70 = v67
													} else {
														v70 = v59
													}
													v71 = v70
												}
											}
											v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
											v73 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v72)), 88, 4))))
											v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
											v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
											v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 4, 4)))
											v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v75)), 12, 4)))
											v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 88, 4)))
											v79 = base.I32_div_u_s(v76, v78)
											v82 = v73 * (v71 * base.I64_extend_i32_u(v79))
											if base.Ui64(int64(16777216)) <= base.Ui64(v82) {
												v85 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))))
												v87 = v85 | int32(1)
												*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 2))) = uint16(v87)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = int32(16777216)
											} else {
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = uint32(v82)
											}
											v105 = int32(0)
											m.G0 = v13 + int32(16)
											return v105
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
func F__ZN16Item_func_rownumC2EP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int64
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v36 int64
	_ = v36
	var v41 int64
	_ = v41
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v151 int32
	_ = v151
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v160 int32
	_ = v160
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	v3 = int32(0)
	v6 = int64(0)
	v9 = m.G0
	v10 = F__ZN4ItemC2EP3THD(m, l0, l1)
	mBase = m.M
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 80, 8))) = v6
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))) = uint16(v3)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(957777707015)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(18519836)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16361128)
	v21 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 2))))
	v23 = v21 & int32(65531)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 68, 2))) = uint16(v23)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 120, 8))) = v6
	v27 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 112, 1))) = uint8(v27)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 104, 8))) = v6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 96, 4))) = v3
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 128, 4))) = v3
	v36 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18519924, 0, 4))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = int32(16359296)
	v41 = v36 * int64(21)
	if base.I32_wrap_i64(int64(base.Ui64(v41)>>(uint(int64(32))%64))) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v46 = int32(-1)
	goto L3
L2:
	;
	v46 = base.I32_wrap_i64(v41)
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = v46
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 2320, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4))) = v49
	goto L4
L4:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v53 = F_alloc_root(m, v51, int32(8))
	mBase = m.M
	v54 = m.ExcPending
	if v54 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v53 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L6:
	;
	m.ExcPending = 0
	m.G0 = v9
	F__ZSt9terminatev(m)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	goto L5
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
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 132, 4)))
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 496, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 496, 4))) = v81 | int32(16)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 4058, 4))) = v86 | int32(2097152)
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4058, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 4058, 4))) = v91 & int32(-2049)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 2320, 4)))
	if v95 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L11:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4))) = int32(0)
	goto L10
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4))) = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 4))) = int32(18584248)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 388, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71)), 0, 4))) = v53
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 388, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 388, 4))) = v74
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 392, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 392, 4))) = v76 + int32(1)
	goto L10
L14:
	;
	v151 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 132, 4)))
	if v151 != 0 {
		goto L28
	} else {
		goto L29
	}
L15:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 4)))
	if v98 == int32(0) {
		v131 = v95
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 1))))
	v141 = v139 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v131)), 40, 1))) = uint8(v141)
	goto L14
L17:
	;
	v102 = v90 + int32(120)
	if v98 == v102 {
		v131 = v95
		goto L16
	} else {
		goto L18
	}
L18:
	;
	v104 = v95
	v107 = v98
	goto L19
L19:
	;
	v112 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 40, 1))))
	v113 = int32(2)
	v114 = v112 | v113
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 40, 1))) = uint8(v114)
	v116 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 40, 1))))
	v118 = v116 | v113
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107)), 40, 1))) = uint8(v118)
	goto L21
L20:
	;
	v131 = v121
	goto L16
L21:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v104)), 8, 4)))
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 8, 4)))
	goto L24
L22:
	;
	if v121 == int32(0) {
		goto L14
	} else {
		goto L25
	}
L24:
	;
	goto L22
L25:
	;
	v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 8, 4)))
	if v127 == int32(0) {
		v131 = v121
		goto L16
	} else {
		goto L26
	}
L26:
	;
	if v127 != v102 {
		v104 = v121
		v107 = v127
		goto L19
	} else {
		goto L27
	}
L27:
	;
	goto L20
L28:
	;
	v152 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 40, 1))))
	v154 = v152 | int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v151)), 40, 1))) = uint8(v154)
	goto L30
L29:
	;
	goto L30
L30:
	;
	v156 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))))
	v158 = v156 | int32(32)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 70, 2))) = uint16(v158)
	v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 4, 4)))
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161<<(uint(int32(2))%32)+int32(27473744))), 2, 2))))
	if v166&int32(260) != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 108, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 108, 4))) = v169 | int32(64)
	goto L33
L32:
	;
	goto L33
L33:
	;
	return v10
}
func F__ZN16Item_func_strcmpD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	v3 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16234144)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))))
	if v6 == int32(1) {
		v9 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 172, 1))) = uint8(v9)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
		F_my_free(m, v11)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			m.ExcPending = 0
			m.G0 = v3
			F__ZSt9terminatev(m)
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
			if v22 == int32(1) {
				v25 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
				v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
				F_my_free(m, v27)
				mBase = m.M
				v29 = m.ExcPending
				if v29 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v35 = m.ExcPending
					if v35 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v38 == int32(1) {
						v41 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v43)
						mBase = m.M
						v45 = m.ExcPending
						if v45 != 0 {
							m.ExcPending = 0
							m.G0 = v3
							F__ZSt9terminatev(m)
							mBase = m.M
							v51 = m.ExcPending
							if v51 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		}
	} else {
		v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))))
		if v22 == int32(1) {
			v25 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 1))) = uint8(v25)
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			F_my_free(m, v27)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				m.ExcPending = 0
				m.G0 = v3
				F__ZSt9terminatev(m)
				mBase = m.M
				v35 = m.ExcPending
				if v35 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v38 == int32(1) {
					v41 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v43)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						m.ExcPending = 0
						m.G0 = v3
						F__ZSt9terminatev(m)
						mBase = m.M
						v51 = m.ExcPending
						if v51 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
			v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
			if v38 == int32(1) {
				v41 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v41)
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
				F_my_free(m, v43)
				mBase = m.M
				v45 = m.ExcPending
				if v45 != 0 {
					m.ExcPending = 0
					m.G0 = v3
					F__ZSt9terminatev(m)
					mBase = m.M
					v51 = m.ExcPending
					if v51 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					return l0
				}
			} else {
				return l0
			}
		}
	}
}
func F__ZN16Item_func_tocharD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v27 int32
	_ = v27
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	v4 = m.G0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16665092)
	v8 = l0 + int32(140)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
	if v9 == int32(0) {
		v12, v12__h = 0x0, 0x0
		base.Simd_p_v128_store(m, v8, int32(0), v12, v12__h)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
		v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
		if v47 == int32(1) {
			v50 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v50)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
			F_my_free(m, v52)
			mBase = m.M
			v54 = m.ExcPending
			if v54 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v60 = m.ExcPending
				if v60 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				return l0
			}
		} else {
			return l0
		}
	} else {
		v15 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v15)
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 4)))
		F_my_free(m, v17)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			m.ExcPending = 0
			m.G0 = v4
			F__ZSt9terminatev(m)
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			v28, v28__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v8, int32(0), v28, v28__h)
			v31 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))))
			if v31 != int32(1) {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
				v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
				if v47 == int32(1) {
					v50 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v50)
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
					F_my_free(m, v52)
					mBase = m.M
					v54 = m.ExcPending
					if v54 != 0 {
						m.ExcPending = 0
						m.G0 = v4
						F__ZSt9terminatev(m)
						mBase = m.M
						v60 = m.ExcPending
						if v60 != 0 {
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						return l0
					}
				} else {
					return l0
				}
			} else {
				v34 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 1))) = uint8(v34)
				F_my_free(m, int32(0))
				mBase = m.M
				v38 = m.ExcPending
				if v38 != 0 {
					m.ExcPending = 0
					m.G0 = v4
					F__ZSt9terminatev(m)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16258368)
					v47 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))))
					if v47 == int32(1) {
						v50 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 1))) = uint8(v50)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
						F_my_free(m, v52)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							m.ExcPending = 0
							m.G0 = v4
							F__ZSt9terminatev(m)
							mBase = m.M
							v60 = m.ExcPending
							if v60 != 0 {
								return int32(0)
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							return l0
						}
					} else {
						return l0
					}
				}
			}
		}
	}
}
func F__ZN16Item_func_trt_id18fix_length_and_decEP3THD(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(20)
	return int32(0)
}
func F__ZN16Item_null_result15is_result_fieldEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	return base.B2i32(v2 != int32(0))
}
func F__ZN16Item_proc_string3setEx(m *base.Module, l0 int32, l1 int64) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	v6 = m.G1
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6+int32(372))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 2500, 4)))
	v11 = F__ZN6String7set_intExbPK15charset_info_st(m, l0+int32(80), l1, int32(0), v10)
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return
	} else {
		return
	}
}
func F__ZN16Item_proc_string7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 104, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 64, 4)))
	v18 = m.T0[v17].(func(*base.Module, int32, int32, int32, int32, int32, int32) int64)(m, v9, v10, v11, int32(10), int32(0), v7+int32(12))
	mBase = m.M
	v21 = m.ExcPending
	if v21 != 0 {
		return int64(0)
	} else {
		m.G0 = v7 + int32(16)
		return v18
	}
}
func F__ZN16Item_sp_variable10val_nativeEP3THDP6Native(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 672, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 152, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v12)
			return v12
		}
	}
}
func F__ZN16Item_sp_variable4sendEP8ProtocolP8st_value(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 672, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 84, 4)))
		v12 = m.T0[v11].(func(*base.Module, int32, int32, int32) int32)(m, v6, l1, l2)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			return v12
		}
	}
}
func F__ZN16Item_sum_min_max17no_rows_in_resultEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))))
	if v3 == int32(1) {
		v6 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 200, 1))) = uint8(v6)
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 74, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 201, 1))) = uint8(v9)
		v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))))
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v6)
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 896, 4)))
		m.T0[v15].(func(*base.Module, int32))(m, l0)
		mBase = m.M
		v17 = m.ExcPending
		if v17 != 0 {
			return
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 1))) = uint8(v11)
			return
		}
	} else {
		return
	}
}
func F__ZN16Item_sum_min_max7val_intEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int64
	_ = v17
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 == int32(0) {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 132, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32) int64)(m, v7)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int64(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			v17 = v10
			return v17
		}
	} else {
		v17 = int64(0)
		return v17
	}
}
func F__ZN16Item_sum_min_max7val_strEP6String(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	v3 = int32(0)
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))))
	if v4 == v3 {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 148, 4)))
		v10 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, v7, l1)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			return int32(0)
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 74, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 74, 1))) = uint8(v15)
			v17 = v10
			return v17
		}
	} else {
		v17 = v3
		return v17
	}
}
func F__ZN16Item_type_holder8get_dateEP3THDP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return int32(1)
}
func F__ZN16Item_window_func18update_used_tablesEv(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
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
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	var v64 int32
	_ = v64
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = int64(0)
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 300, 4)))
	m.T0[v9].(func(*base.Module, int32))(m, v7)
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 236, 4)))
	v16 = m.T0[v15].(func(*base.Module, int32) int64)(m, v13)
	mBase = m.M
	v17 = m.ExcPending
	if v17 != 0 {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v16 | v18
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	if v23 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v26 = v23
	goto L7
L5:
	;
	v45 = v21
	goto L6
L6:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 4, 4)))
	if v47 != 0 {
		goto L12
	} else {
		goto L13
	}
L7:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 300, 4)))
	m.T0[v30].(func(*base.Module, int32))(m, v28)
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L1
	} else {
		goto L9
	}
L8:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 4)))
	v45 = v41
	goto L6
L9:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 4)))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 236, 4)))
	v35 = m.T0[v34].(func(*base.Module, int32) int64)(m, v28)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v35 | v37
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4)))
	if v40 != 0 {
		v26 = v40
		goto L7
	} else {
		goto L11
	}
L11:
	;
	goto L8
L12:
	;
	v50 = v47
	goto L15
L13:
	;
	goto L14
L14:
	;
	return
L15:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 4, 4)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 300, 4)))
	m.T0[v54].(func(*base.Module, int32))(m, v52)
	mBase = m.M
	v56 = m.ExcPending
	if v56 != 0 {
		goto L1
	} else {
		goto L17
	}
L16:
	;
	goto L14
L17:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 236, 4)))
	v59 = m.T0[v58].(func(*base.Module, int32) int64)(m, v52)
	mBase = m.M
	v60 = m.ExcPending
	if v60 != 0 {
		goto L1
	} else {
		goto L18
	}
L18:
	;
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v59 | v61
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 0, 4)))
	if v64 != 0 {
		v50 = v64
		goto L15
	} else {
		goto L19
	}
L19:
	;
	goto L16
}
