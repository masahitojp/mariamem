package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___nl_langinfo_l(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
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
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	if l0 == int32(14) {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		if v9 != 0 {
			v10 = int32(8808683)
		} else {
			v10 = int32(8764423)
		}
		return v10
	} else {
		v13 = l0 >> (uint(int32(16)) % 32)
		v14 = int32(65535)
		v15 = l0 & v14
		if v15 != v14 {
			v29 = int32(8951523)
			switch v13 - int32(1) {
			case 0:
				if base.Ui32(int32(1)) < base.Ui32(v15) {
					v72 = v29
				} else {
					v43 = int32(15895704)
					if v15 != 0 {
						v44 = v43
						v46 = v15
						for {
							v48 = F_strlen(m, v44)
							mBase = m.M
							v50 = int32(1)
							v51 = v48 + v44 + v50
							v53 = v46 - v50
							if v53 != 0 {
								v44 = v51
								v46 = v53
								continue
							} else {
								break
							}
							break
						}
						v54 = v51
					} else {
						v54 = v43
					}
					if v13 == int32(1) {
						v72 = v54
					} else {
						v60 = v54
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
						if v64 == int32(0) {
							v72 = v60
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
							v71 = F___lctrans_impl(m, v60, v70)
							mBase = m.M
							v72 = v71
						}
					}
				}
			case 1:
				if base.Ui32(int32(49)) < base.Ui32(v15) {
					v72 = v29
				} else {
					v43 = int32(15895712)
					if v15 != 0 {
						v44 = v43
						v46 = v15
						for {
							v48 = F_strlen(m, v44)
							mBase = m.M
							v50 = int32(1)
							v51 = v48 + v44 + v50
							v53 = v46 - v50
							if v53 != 0 {
								v44 = v51
								v46 = v53
								continue
							} else {
								break
							}
							break
						}
						v54 = v51
					} else {
						v54 = v43
					}
					if v13 == int32(1) {
						v72 = v54
					} else {
						v60 = v54
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
						if v64 == int32(0) {
							v72 = v60
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
							v71 = F___lctrans_impl(m, v60, v70)
							mBase = m.M
							v72 = v71
						}
					}
				}
			default:
				v72 = v29
			case 3:
				if v15 == int32(0) {
					v60 = v29
					v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
					if v64 == int32(0) {
						v72 = v60
					} else {
						v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
						v71 = F___lctrans_impl(m, v60, v70)
						mBase = m.M
						v72 = v71
					}
				} else {
					v72 = v29
				}
			case 4:
				if base.Ui32(int32(3)) < base.Ui32(v15) {
					v72 = v29
				} else {
					v43 = int32(15896032)
					if v15 != 0 {
						v44 = v43
						v46 = v15
						for {
							v48 = F_strlen(m, v44)
							mBase = m.M
							v50 = int32(1)
							v51 = v48 + v44 + v50
							v53 = v46 - v50
							if v53 != 0 {
								v44 = v51
								v46 = v53
								continue
							} else {
								break
							}
							break
						}
						v54 = v51
					} else {
						v54 = v43
					}
					if v13 == int32(1) {
						v72 = v54
					} else {
						v60 = v54
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
						if v64 == int32(0) {
							v72 = v60
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
							v71 = F___lctrans_impl(m, v60, v70)
							mBase = m.M
							v72 = v71
						}
					}
				}
			}
			return v72
		} else {
			if int32(5) < v13 {
				v29 = int32(8951523)
				switch v13 - int32(1) {
				case 0:
					if base.Ui32(int32(1)) < base.Ui32(v15) {
						v72 = v29
					} else {
						v43 = int32(15895704)
						if v15 != 0 {
							v44 = v43
							v46 = v15
							for {
								v48 = F_strlen(m, v44)
								mBase = m.M
								v50 = int32(1)
								v51 = v48 + v44 + v50
								v53 = v46 - v50
								if v53 != 0 {
									v44 = v51
									v46 = v53
									continue
								} else {
									break
								}
								break
							}
							v54 = v51
						} else {
							v54 = v43
						}
						if v13 == int32(1) {
							v72 = v54
						} else {
							v60 = v54
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
							if v64 == int32(0) {
								v72 = v60
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
								v71 = F___lctrans_impl(m, v60, v70)
								mBase = m.M
								v72 = v71
							}
						}
					}
				case 1:
					if base.Ui32(int32(49)) < base.Ui32(v15) {
						v72 = v29
					} else {
						v43 = int32(15895712)
						if v15 != 0 {
							v44 = v43
							v46 = v15
							for {
								v48 = F_strlen(m, v44)
								mBase = m.M
								v50 = int32(1)
								v51 = v48 + v44 + v50
								v53 = v46 - v50
								if v53 != 0 {
									v44 = v51
									v46 = v53
									continue
								} else {
									break
								}
								break
							}
							v54 = v51
						} else {
							v54 = v43
						}
						if v13 == int32(1) {
							v72 = v54
						} else {
							v60 = v54
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
							if v64 == int32(0) {
								v72 = v60
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
								v71 = F___lctrans_impl(m, v60, v70)
								mBase = m.M
								v72 = v71
							}
						}
					}
				default:
					v72 = v29
				case 3:
					if v15 == int32(0) {
						v60 = v29
						v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
						if v64 == int32(0) {
							v72 = v60
						} else {
							v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
							v71 = F___lctrans_impl(m, v60, v70)
							mBase = m.M
							v72 = v71
						}
					} else {
						v72 = v29
					}
				case 4:
					if base.Ui32(int32(3)) < base.Ui32(v15) {
						v72 = v29
					} else {
						v43 = int32(15896032)
						if v15 != 0 {
							v44 = v43
							v46 = v15
							for {
								v48 = F_strlen(m, v44)
								mBase = m.M
								v50 = int32(1)
								v51 = v48 + v44 + v50
								v53 = v46 - v50
								if v53 != 0 {
									v44 = v51
									v46 = v53
									continue
								} else {
									break
								}
								break
							}
							v54 = v51
						} else {
							v54 = v43
						}
						if v13 == int32(1) {
							v72 = v54
						} else {
							v60 = v54
							v64 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 1))))
							if v64 == int32(0) {
								v72 = v60
							} else {
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
								v71 = F___lctrans_impl(m, v60, v70)
								mBase = m.M
								v72 = v71
							}
						}
					}
				}
				return v72
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v13<<(uint(int32(2))%32))), 0, 4)))
				if v23 != 0 {
					v27 = v23 + int32(8)
				} else {
					v27 = int32(8796173)
				}
				return v27
			}
		}
	}
}
