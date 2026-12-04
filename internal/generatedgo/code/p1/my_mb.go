package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_mb_wc_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	if base.Ui32(l3) <= base.Ui32(l2) {
		v20 = int32(-101)
	} else {
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 60, 4)))
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v9 = int32(1)
		v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7+v8<<(uint(v9)%32))), 0, 2))))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v12
		if v12 != 0 {
			v20 = v9
		} else {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
			if v17 != 0 {
				v18 = int32(-1)
			} else {
				v18 = int32(1)
			}
			v20 = v18
		}
	}
	return v20
}
func F_my_mb_wc_euc_kr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v44 int32
	_ = v44
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v77 int32
	_ = v77
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v11 = v9 & int32(255)
		if int32(0) <= v9 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v11
			return int32(1)
		} else {
			if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
				return int32(-102)
			} else {
				v22 = int32(0)
				if v11 == int32(128) {
					v77 = v22
					return v77
				} else {
					if v11 == int32(255) {
						v77 = v22
						return v77
					} else {
						v27 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if base.Ui32((v27+int32(1))&int32(255)) <= base.Ui32(int32(129)) {
							if base.Ui32((v27&int32(223)-int32(91))&int32(255)) < base.Ui32(int32(230)) {
								v77 = v22
								return v77
							} else {
								v44 = v11<<(uint(int32(8))%32) | v27
								if base.Ui32(v44-int32(33089)) < base.Ui32(int32(18366)) {
									v57 = int32(-66178)
									v58 = int32(15171296)
									v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v44<<(uint(int32(1))%32)+v57)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v63
									if v63 == int32(0) {
										v77 = int32(-2)
										return v77
									} else {
										return int32(2)
									}
								} else {
									if base.Ui32(int32(13150)) <= base.Ui32(v44-int32(51873)) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
										v77 = int32(-2)
										return v77
									} else {
										v57 = int32(-103746)
										v58 = int32(15208032)
										v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v44<<(uint(int32(1))%32)+v57)), 0, 2))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v63
										if v63 == int32(0) {
											v77 = int32(-2)
											return v77
										} else {
											return int32(2)
										}
									}
								}
							}
						} else {
							v44 = v11<<(uint(int32(8))%32) | v27
							if base.Ui32(v44-int32(33089)) < base.Ui32(int32(18366)) {
								v57 = int32(-66178)
								v58 = int32(15171296)
								v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v44<<(uint(int32(1))%32)+v57)), 0, 2))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v63
								if v63 == int32(0) {
									v77 = int32(-2)
									return v77
								} else {
									return int32(2)
								}
							} else {
								if base.Ui32(int32(13150)) <= base.Ui32(v44-int32(51873)) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = int32(0)
									v77 = int32(-2)
									return v77
								} else {
									v57 = int32(-103746)
									v58 = int32(15208032)
									v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58+v44<<(uint(int32(1))%32)+v57)), 0, 2))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v63
									if v63 == int32(0) {
										v77 = int32(-2)
										return v77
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
func F_my_mb_wc_eucjpms(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v67 int32
	_ = v67
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v92 int32
	_ = v92
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	if base.Ui32(l3) <= base.Ui32(l2) {
		return int32(-101)
	} else {
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
		v10 = base.I32_extend8_s(v9)
		if int32(0) <= v10 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v9
			return int32(1)
		} else {
			if base.Ui32((v10+int32(95))&int32(255)) <= base.Ui32(int32(93)) {
				v22 = int32(2)
				if base.Ui32(l3) < base.Ui32(l2+v22) {
					return int32(-102)
				} else {
					v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
					v34 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9<<(uint(int32(9))%32)|v30<<(uint(int32(1))%32))), 14633248, 2))))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v34
					if v34 != 0 {
						v100 = v22
						return v100
					} else {
						v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if base.Ui32(int32(162)) <= base.Ui32((v38+int32(1))&int32(255)) {
							v45 = int32(-2)
						} else {
							v45 = int32(0)
						}
						return v45
					}
				}
			} else {
				v47 = int32(0)
				switch v9 - int32(142) {
				case 0:
					if base.Ui32(l3) < base.Ui32(l2+int32(2)) {
						return int32(-102)
					} else {
						v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						if base.Ui32((v55+int32(32))&int32(255)) < base.Ui32(int32(193)) {
							v100 = v47
							return v100
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v55 + int32(65216)
							return int32(2)
						}
					}
				case 1:
					v67 = int32(3)
					if base.Ui32(l3) < base.Ui32(l2+v67) {
						return int32(-103)
					} else {
						v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73<<(uint(int32(9))%32)|v76<<(uint(int32(1))%32))), 14764320, 2))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v80
						if v80 != 0 {
							v100 = v67
							return v100
						} else {
							v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))))
							if base.Ui32((v82+int32(1))&int32(255)) < base.Ui32(int32(162)) {
								return int32(0)
							} else {
								v92 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))))
								if base.Ui32(v92) < base.Ui32(int32(161)) {
									v100 = int32(0)
								} else {
									if v92 != int32(255) {
										v99 = int32(-3)
									} else {
										v99 = int32(0)
									}
									v100 = v99
								}
								return v100
							}
						}
					}
				default:
					v100 = v47
					return v100
				}
			}
		}
	}
}
func F_my_mb_wc_utf8mb3_quick(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v77 int32
	_ = v77
	v4 = int32(0)
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v10 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		v12 = v10 & int32(255)
		if int32(0) <= v10 {
			v71 = v12
			v72 = int32(1)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
			v77 = v72
			return v77
		} else {
			if base.Ui32(v10) < base.Ui32(int32(-62)) {
				v77 = v4
				return v77
			} else {
				if base.Ui32(v10) <= base.Ui32(int32(-33)) {
					if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
						return int32(-102)
					} else {
						v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						v29 = (v25 ^ int32(-128)) & int32(255)
						if base.Ui32(int32(63)) < base.Ui32(v29) {
							v77 = v4
						} else {
							v71 = v12<<(uint(int32(6))%32)&int32(1984) | v29
							v72 = int32(2)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
							v77 = v72
						}
						return v77
					}
				} else {
					if base.Ui32(int32(-17)) < base.Ui32(v10) {
						v77 = v4
						return v77
					} else {
						if base.Ui32(l2) < base.Ui32(l1+int32(3)) {
							return int32(-103)
						} else {
							v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							if int32(-65) < v45 {
								v77 = v4
							} else {
								v48 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
								if int32(-65) < v48 {
									v77 = v4
								} else {
									if base.B2i32(v10 == int32(-32))&base.B2i32(base.Ui32(v45) < base.Ui32(int32(-96))) != 0 {
										v77 = v4
									} else {
										v56 = int32(63)
										v71 = v48&v56 | (v12<<(uint(int32(12))%32)&int32(61440) | v45&v56<<(uint(int32(6))%32))
										v72 = int32(3)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v71
										v77 = v72
									}
								}
							}
							return v77
						}
					}
				}
			}
		}
	}
}
