package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN10lock_sys_t10hash_latch16try_acquire_spinEv(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	v2 = int32(0)
	v3 = int32(1)
	v7 = base.AtomicRmwCmpxchg32(m, l0, v2, v2, int32(-2147483648))
	if v7 == v2 {
		v100 = v3
	} else {
		v10 = int32(0)
		v13 = base.AtomicRmwCmpxchg32(m, l0, v10, v10, int32(-2147483648))
		if v13 == v10 {
			v100 = v3
		} else {
			v16 = int32(0)
			v19 = base.AtomicRmwCmpxchg32(m, l0, v16, v16, int32(-2147483648))
			if v19 == v16 {
				v100 = v3
			} else {
				v22 = int32(0)
				v25 = base.AtomicRmwCmpxchg32(m, l0, v22, v22, int32(-2147483648))
				if v25 == v22 {
					v100 = v3
				} else {
					v28 = int32(0)
					v31 = base.AtomicRmwCmpxchg32(m, l0, v28, v28, int32(-2147483648))
					if v31 == v28 {
						v100 = v3
					} else {
						v34 = int32(0)
						v37 = base.AtomicRmwCmpxchg32(m, l0, v34, v34, int32(-2147483648))
						if v37 == v34 {
							v100 = v3
						} else {
							v40 = int32(0)
							v43 = base.AtomicRmwCmpxchg32(m, l0, v40, v40, int32(-2147483648))
							if v43 == v40 {
								v100 = v3
							} else {
								v46 = int32(0)
								v49 = base.AtomicRmwCmpxchg32(m, l0, v46, v46, int32(-2147483648))
								if v49 == v46 {
									v100 = v3
								} else {
									v52 = int32(0)
									v55 = base.AtomicRmwCmpxchg32(m, l0, v52, v52, int32(-2147483648))
									if v55 == v52 {
										v100 = v3
									} else {
										v58 = int32(0)
										v61 = base.AtomicRmwCmpxchg32(m, l0, v58, v58, int32(-2147483648))
										if v61 == v58 {
											v100 = v3
										} else {
											v64 = int32(0)
											v67 = base.AtomicRmwCmpxchg32(m, l0, v64, v64, int32(-2147483648))
											if v67 == v64 {
												v100 = v3
											} else {
												v70 = int32(0)
												v73 = base.AtomicRmwCmpxchg32(m, l0, v70, v70, int32(-2147483648))
												if v73 == v70 {
													v100 = v3
												} else {
													v76 = int32(0)
													v79 = base.AtomicRmwCmpxchg32(m, l0, v76, v76, int32(-2147483648))
													if v79 == v76 {
														v100 = v3
													} else {
														v82 = int32(0)
														v85 = base.AtomicRmwCmpxchg32(m, l0, v82, v82, int32(-2147483648))
														if v85 == v82 {
															v100 = v3
														} else {
															v88 = int32(0)
															v91 = base.AtomicRmwCmpxchg32(m, l0, v88, v88, int32(-2147483648))
															if v91 == v88 {
																v100 = v3
															} else {
																v94 = int32(0)
																v97 = base.AtomicRmwCmpxchg32(m, l0, v94, v94, int32(-2147483648))
																v100 = base.B2i32(v97 == v94)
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
	return v100
}
