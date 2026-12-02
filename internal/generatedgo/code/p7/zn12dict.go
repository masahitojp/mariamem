package p7

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN12dict_table_t23lock_mutex_trylock_spinEv(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v145 int32
	_ = v145
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v157 int32
	_ = v157
	v7 = l0 + int32(280)
	v9 = int32(0)
	v13 = base.AtomicRmwCmpxchg32(m, v7, v9, v9, int32(2147483647))
	if v13 != 0 {
		v14 = int32(10)
	} else {
		v14 = v9
	}
	v15 = int32(1)
	if v14 == int32(0) {
		v157 = v15
	} else {
		v19 = int32(0)
		v23 = base.AtomicRmwCmpxchg32(m, v7, v19, v19, int32(2147483647))
		if v23 != 0 {
			v24 = int32(10)
		} else {
			v24 = v19
		}
		if v24 == int32(0) {
			v157 = v15
		} else {
			v28 = int32(0)
			v32 = base.AtomicRmwCmpxchg32(m, v7, v28, v28, int32(2147483647))
			if v32 != 0 {
				v33 = int32(10)
			} else {
				v33 = v28
			}
			if v33 == int32(0) {
				v157 = v15
			} else {
				v37 = int32(0)
				v41 = base.AtomicRmwCmpxchg32(m, v7, v37, v37, int32(2147483647))
				if v41 != 0 {
					v42 = int32(10)
				} else {
					v42 = v37
				}
				if v42 == int32(0) {
					v157 = v15
				} else {
					v46 = int32(0)
					v50 = base.AtomicRmwCmpxchg32(m, v7, v46, v46, int32(2147483647))
					if v50 != 0 {
						v51 = int32(10)
					} else {
						v51 = v46
					}
					if v51 == int32(0) {
						v157 = v15
					} else {
						v55 = int32(0)
						v59 = base.AtomicRmwCmpxchg32(m, v7, v55, v55, int32(2147483647))
						if v59 != 0 {
							v60 = int32(10)
						} else {
							v60 = v55
						}
						if v60 == int32(0) {
							v157 = v15
						} else {
							v64 = int32(0)
							v68 = base.AtomicRmwCmpxchg32(m, v7, v64, v64, int32(2147483647))
							if v68 != 0 {
								v69 = int32(10)
							} else {
								v69 = v64
							}
							if v69 == int32(0) {
								v157 = v15
							} else {
								v73 = int32(0)
								v77 = base.AtomicRmwCmpxchg32(m, v7, v73, v73, int32(2147483647))
								if v77 != 0 {
									v78 = int32(10)
								} else {
									v78 = v73
								}
								if v78 == int32(0) {
									v157 = v15
								} else {
									v82 = int32(0)
									v86 = base.AtomicRmwCmpxchg32(m, v7, v82, v82, int32(2147483647))
									if v86 != 0 {
										v87 = int32(10)
									} else {
										v87 = v82
									}
									if v87 == int32(0) {
										v157 = v15
									} else {
										v91 = int32(0)
										v95 = base.AtomicRmwCmpxchg32(m, v7, v91, v91, int32(2147483647))
										if v95 != 0 {
											v96 = int32(10)
										} else {
											v96 = v91
										}
										if v96 == int32(0) {
											v157 = v15
										} else {
											v100 = int32(0)
											v104 = base.AtomicRmwCmpxchg32(m, v7, v100, v100, int32(2147483647))
											if v104 != 0 {
												v105 = int32(10)
											} else {
												v105 = v100
											}
											if v105 == int32(0) {
												v157 = v15
											} else {
												v109 = int32(0)
												v113 = base.AtomicRmwCmpxchg32(m, v7, v109, v109, int32(2147483647))
												if v113 != 0 {
													v114 = int32(10)
												} else {
													v114 = v109
												}
												if v114 == int32(0) {
													v157 = v15
												} else {
													v118 = int32(0)
													v122 = base.AtomicRmwCmpxchg32(m, v7, v118, v118, int32(2147483647))
													if v122 != 0 {
														v123 = int32(10)
													} else {
														v123 = v118
													}
													if v123 == int32(0) {
														v157 = v15
													} else {
														v127 = int32(0)
														v131 = base.AtomicRmwCmpxchg32(m, v7, v127, v127, int32(2147483647))
														if v131 != 0 {
															v132 = int32(10)
														} else {
															v132 = v127
														}
														if v132 == int32(0) {
															v157 = v15
														} else {
															v136 = int32(0)
															v140 = base.AtomicRmwCmpxchg32(m, v7, v136, v136, int32(2147483647))
															if v140 != 0 {
																v141 = int32(10)
															} else {
																v141 = v136
															}
															if v141 == int32(0) {
																v157 = v15
															} else {
																v145 = int32(0)
																v149 = base.AtomicRmwCmpxchg32(m, v7, v145, v145, int32(2147483647))
																if v149 != 0 {
																	v150 = int32(10)
																} else {
																	v150 = v145
																}
																v157 = base.B2i32(v150 == int32(0))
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
	return v157
}
