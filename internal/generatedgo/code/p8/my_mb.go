package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_mb_wc_cp932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v12 = v10 & int32(255)
		if int32(0) <= v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
			return int32(1)
		} else {
			if base.Ui32((v10+int32(95))&int32(255)) <= base.Ui32(int32(62)) {
				v24 = int32(1)
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(v24)%32))), 13797968, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v26
				return v24
			} else {
				v30 = int32(2)
				if base.Ui32(l3) < base.Ui32(l2+v30) {
					return int32(-102)
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(9))%32)|v38<<(uint(int32(1))%32))), 13797968, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
					if v42 != 0 {
						v78 = v30
						return v78
					} else {
						v44 = int32(0)
						if base.B2i32(v10 != int32(-128))&base.B2i32(base.Ui32(v10) < base.Ui32(int32(-96))) == v44 {
							if base.Ui32(int32(28)) < base.Ui32((v10+int32(32))&int32(255)) {
								v78 = v44
								return v78
							} else {
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
								if base.Ui32((v58+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
									return int32(-2)
								} else {
									if int32(0) <= base.I32_extend8_s(v58) {
										v78 = v44
									} else {
										if base.Ui32(v58&int32(255)) < base.Ui32(int32(253)) {
											v76 = int32(-2)
										} else {
											v76 = int32(0)
										}
										v78 = v76
									}
									return v78
								}
							}
						} else {
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
							if base.Ui32((v58+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
								return int32(-2)
							} else {
								if int32(0) <= base.I32_extend8_s(v58) {
									v78 = v44
								} else {
									if base.Ui32(v58&int32(255)) < base.Ui32(int32(253)) {
										v76 = int32(-2)
									} else {
										v76 = int32(0)
									}
									v78 = v76
								}
								return v78
							}
						}
					}
				}
			}
		}
	}
}
func F_my_mb_wc_gb2312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v39 int32
	_ = v39
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v78 int32
	_ = v78
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v10 = base.I32_extend8_s(v9)
		if int32(0) <= v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
			return int32(1)
		} else {
			if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
				return int32(-102)
			} else {
				v21 = int32(0)
				if base.Ui32(int32(86)) < base.Ui32((v10+int32(95))&int32(255)) {
					v78 = v21
					return v78
				} else {
					v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					if base.Ui32((v28+int32(1))&int32(255)) < base.Ui32(int32(162)) {
						v78 = v21
						return v78
					} else {
						v39 = (v9<<(uint(int32(8))%32) | v28) & int32(32639)
						if base.Ui32(v39-int32(8481)) < base.Ui32(int32(1336)) {
							v58 = int32(-16962)
							v59 = int32(15315968)
							v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v39<<(uint(int32(1))%32)+v58)), 0, 2))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v64
							if v64 == int32(0) {
								v78 = int32(-2)
								return v78
							} else {
								return int32(2)
							}
						} else {
							if base.Ui32(v39-int32(10017)) < base.Ui32(int32(591)) {
								v58 = int32(-20034)
								v59 = int32(15318640)
								v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v39<<(uint(int32(1))%32)+v58)), 0, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v64
								if v64 == int32(0) {
									v78 = int32(-2)
									return v78
								} else {
									return int32(2)
								}
							} else {
								if base.Ui32(int32(18270)) <= base.Ui32(v39-int32(12321)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
									v78 = int32(-2)
									return v78
								} else {
									v58 = int32(-24642)
									v59 = int32(15319824)
									v64 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59+v39<<(uint(int32(1))%32)+v58)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v64
									if v64 == int32(0) {
										v78 = int32(-2)
										return v78
									} else {
										return int32(2)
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
func F_my_mb_wc_sjis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v58 int32
	_ = v58
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v12 = v10 & int32(255)
		if int32(0) <= v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
			return int32(1)
		} else {
			if base.Ui32((v10+int32(95))&int32(255)) <= base.Ui32(int32(62)) {
				v24 = int32(1)
				v26 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(v24)%32))), 15581616, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v26
				return v24
			} else {
				v30 = int32(2)
				if base.Ui32(l3) < base.Ui32(l2+v30) {
					return int32(-102)
				} else {
					v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					v42 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12<<(uint(int32(9))%32)|v38<<(uint(int32(1))%32))), 15581616, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v42
					if v42 != 0 {
						v78 = v30
						return v78
					} else {
						v44 = int32(0)
						if base.B2i32(v10 != int32(-128))&base.B2i32(base.Ui32(v10) < base.Ui32(int32(-96))) == v44 {
							if base.Ui32(int32(28)) < base.Ui32((v10+int32(32))&int32(255)) {
								v78 = v44
								return v78
							} else {
								v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
								if base.Ui32((v58+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
									return int32(-2)
								} else {
									if int32(0) <= base.I32_extend8_s(v58) {
										v78 = v44
									} else {
										if base.Ui32(v58&int32(255)) < base.Ui32(int32(253)) {
											v76 = int32(-2)
										} else {
											v76 = int32(0)
										}
										v78 = v76
									}
									return v78
								}
							}
						} else {
							v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
							if base.Ui32((v58+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
								return int32(-2)
							} else {
								if int32(0) <= base.I32_extend8_s(v58) {
									v78 = v44
								} else {
									if base.Ui32(v58&int32(255)) < base.Ui32(int32(253)) {
										v76 = int32(-2)
									} else {
										v76 = int32(0)
									}
									v78 = v76
								}
								return v78
							}
						}
					}
				}
			}
		}
	}
}
func F_my_mb_wc_tis620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	if base.Ui32(l3) <= base.Ui32(l2) {
		v18 = int32(-101)
	} else {
		v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v8 = int32(1)
		v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7<<(uint(v8)%32))), 15844032, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v10
		if v7 != 0 {
			v18 = v8
		} else {
			v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			if v15 != 0 {
				v16 = int32(-1)
			} else {
				v16 = int32(1)
			}
			v18 = v16
		}
	}
	return v18
}
