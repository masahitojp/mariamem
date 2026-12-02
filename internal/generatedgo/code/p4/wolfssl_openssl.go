package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OPENSSL_cleanse(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	if l0 == int32(0) {
	} else {
		v7 = base.AtomicFence(m)
		if l0&int32(3) == int32(0) {
			v56 = l0
			v57 = l1
			if base.Ui32(int32(4)) <= base.Ui32(v57) {
				v63 = v57 & int32(-4)
				if v63 != 0 {
					base.MemoryFill(m, v56, int32(0), v63)
				} else {
				}
				v69 = v56 + v63
				v70 = v57 & int32(3)
			} else {
				v69 = v56
				v70 = v57
			}
			if v70 == int32(0) {
			} else {
				if v70 == int32(0) {
				} else {
					base.MemoryFill(m, v69, int32(0), v70)
				}
			}
			v78 = base.AtomicFence(m)
		} else {
			if l1 == int32(0) {
			} else {
				v14 = int32(0)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v14)
				v16 = int32(1)
				v17 = l1 - v16
				v19 = l0 + v16
				if v19&int32(3) == v14 {
					v56 = v19
					v57 = v17
					if base.Ui32(int32(4)) <= base.Ui32(v57) {
						v63 = v57 & int32(-4)
						if v63 != 0 {
							base.MemoryFill(m, v56, int32(0), v63)
						} else {
						}
						v69 = v56 + v63
						v70 = v57 & int32(3)
					} else {
						v69 = v56
						v70 = v57
					}
					if v70 == int32(0) {
					} else {
						if v70 == int32(0) {
						} else {
							base.MemoryFill(m, v69, int32(0), v70)
						}
					}
					v78 = base.AtomicFence(m)
				} else {
					if v17 == int32(0) {
					} else {
						v26 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))) = uint8(v26)
						v28 = int32(2)
						v29 = l1 - v28
						v31 = l0 + v28
						if v31&int32(3) == v26 {
							v56 = v31
							v57 = v29
							if base.Ui32(int32(4)) <= base.Ui32(v57) {
								v63 = v57 & int32(-4)
								if v63 != 0 {
									base.MemoryFill(m, v56, int32(0), v63)
								} else {
								}
								v69 = v56 + v63
								v70 = v57 & int32(3)
							} else {
								v69 = v56
								v70 = v57
							}
							if v70 == int32(0) {
							} else {
								if v70 == int32(0) {
								} else {
									base.MemoryFill(m, v69, int32(0), v70)
								}
							}
							v78 = base.AtomicFence(m)
						} else {
							if v29 == int32(0) {
							} else {
								v38 = int32(0)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))) = uint8(v38)
								v40 = int32(3)
								v41 = l1 - v40
								v43 = l0 + v40
								if v43&v40 == v38 {
									v56 = v43
									v57 = v41
									if base.Ui32(int32(4)) <= base.Ui32(v57) {
										v63 = v57 & int32(-4)
										if v63 != 0 {
											base.MemoryFill(m, v56, int32(0), v63)
										} else {
										}
										v69 = v56 + v63
										v70 = v57 & int32(3)
									} else {
										v69 = v56
										v70 = v57
									}
									if v70 == int32(0) {
									} else {
										if v70 == int32(0) {
										} else {
											base.MemoryFill(m, v69, int32(0), v70)
										}
									}
									v78 = base.AtomicFence(m)
								} else {
									if v41 == int32(0) {
									} else {
										v50 = int32(0)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))) = uint8(v50)
										v52 = int32(4)
										v56 = l0 + v52
										v57 = l1 - v52
										if base.Ui32(int32(4)) <= base.Ui32(v57) {
											v63 = v57 & int32(-4)
											if v63 != 0 {
												base.MemoryFill(m, v56, int32(0), v63)
											} else {
											}
											v69 = v56 + v63
											v70 = v57 & int32(3)
										} else {
											v69 = v56
											v70 = v57
										}
										if v70 == int32(0) {
										} else {
											if v70 == int32(0) {
											} else {
												base.MemoryFill(m, v69, int32(0), v70)
											}
										}
										v78 = base.AtomicFence(m)
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return
}
