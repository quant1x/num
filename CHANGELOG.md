# Changelog
All notable changes to this project will be documented in this file.

## [Unreleased]

## [0.8.10] - 2026-12-01
### Changed
- docs[multi]：新增跨语言落地任务计划表
  - 契约层 C1-C3：符号与最小参数集契约表、fixture 生成器、各语言读取器
  - 内核层 N1-N6，语言分工为 Python 研究侧 / Go 工程侧 / C++ 与 Rust 生产核心
  - 交付面 D1-D4：CSV 交换格式（表头仅纯列名）、各语言原生读写、编译产物分发、绘图边界
  - 不做跨语言绑定与 FFI 交付路径，语言之间只经文件格式对接
  - 执行顺序 M0-M8，关键路径 M0 → M1 → M2 → M5 → M8，其余四条线并行插入
  - 缺口与风险：Python spec 未落地、C++ 覆盖不全、fixture 机制缺失、表头方言污染、源码外流

  验证：文档编码复核为 UTF-8 无 BOM、LF、末尾换行；本轮仅新增文档，未改动源码
- feat[multi]：建立 M0 契约地基（NAME-MAP / fixture / 交换格式）
  - 新增 tests/contract：NAME-MAP.tsv 134 行语义契约、排除清单与 go/ast 覆盖校验，num / x32 / x64 公开符号全覆盖
  - 新增 tests/fixtures：Python 生成器产出 36 个 npz，Go / C++ / Rust 三套读取器校验 dtype、shape 与 FNV-1a 校验和
  - 新增 docs/DATA-FORMAT.md：CSV 基线（纯列名表头、空字段表缺失、ISO 8601、幂等写入）与 JSON Lines / 二进制扩展
  - CMake 登记 num_fixture_check 并注册 ctest；BUILDING / AGENTS / PLAN 同步 tests/ 登记与 M0 状态
  - 语义一致性：样本期望值由 NumPy 生成，已与当前 Go 临时基准逐值对拍；median 不排序、diff 方向、Where 条件类型等差异记入契约表
  - 验证：go test ./tests/contract/ ./tests/fixtures/read_go/；ctest --preset release-static（222/222）；cargo clippy -- -D warnings；三语言读取器均 verified 36 fixtures
  - 工单：#17
- test[multi]：M1 内核对齐（116 个 fixture + Go 对拍 + C++ 缺口清单）
  - fixture 扩到 116 个，按层分组：scalar（N1）、elementwise（N2）、reduction（N3）、container（N6）
  - 新增 tests/fixtures/conform：按 meta_semantic 分派到 Go 实现，逐值对拍全部样本
  - 新增 tests/fixtures/CPP-GAPS.md：24 项未落地、6 项 Go 侧不对称、7 项与 NumPy 的已知差异
  - 修正契约表：find 未命中返回 -1、concat1d 为 n×3 列式、ones 按切片长度、variance 仅 f64
  - 三语言读取器对扩后的 116 个样本均通过；生成器重复执行逐字节一致
  - 验证：go test ./tests/...；ctest --preset release-static -R fixtures_npz_read_cpp；cargo clippy -- -D warnings
  - 工单：#18
- feat[go]：M2 窗口与向量化（min_periods 接线 + 滚动 fixture + AVX2/NEON 对拍）
  - Rolling 接线 min_periods：partial window，min>window 不产生窗口；README 与契约表同步
  - 新增 window 组 13 个样本（rolling / rolling_apply / shift / diff / cumprod），fixture 总数 129
  - conform 支持 expected_flat + expected_lengths 的不等长输出；三语言读取器读 129 个样本全部通过
  - 新增 internal/functions/accel_parity_test.go：块边界 1..65，覆盖算术 / 归约 / 比较 / 逻辑 / 累计
  - 修复 Sub_AVX2_F64/F32 跨架构签名不一致：arm64 与 noasm 返回切片，amd64 返回 void，统一为 void
  - 精度结论：f32 Div/Inv 差 1 ulp（fast-math），f32 Dot 用 1e-5 相对容差；其余位级一致
  - 验证：go test ./internal/functions/ ./x32/ ./x64/ .；go test ./tests/...；arm64 交叉编译后 qemu 全通过
  - 工单：#19
- feat[multi]：M3 D2 交换格式落地（Go/C++/Rust CSV 互读互写）
  - 新增 io/ 包：按 D1 带 schema 读写 CSV，表头校验、空字段缺失、inf/-inf、ISO 8601、幂等
  - 新增 C++ csv.h / csv.cpp 与 csv_test.cpp，登记 num_core 与 num_cpp_tests；新增 num_csv_roundtrip 目标
  - 新增 tests/io：Python 驱动器 + Go/C++/Rust 三个往返工具，Python 产 → 三门读并重写 → Python 读回逐值比较
  - 时间口径：Go 归一化 UTC 并写 RFC3339；C++/Rust 只校验格式、保留文本（已在文档写明）
  - D3 依赖 M4 的 Rust crate 与发布流水线，PLAN 标 M3 进行中并新增 D3 缺口行
  - 验证：go test ./io/ ./tests/...；ctest --preset release-static（230/230）；python tests/io/roundtrip.py（ALL PASS）；cargo clippy -D warnings
  - 工单：#20
- feat[rust]：M4 Rust 定型（crate 骨架 + 129 个 fixture 对拍）
  - 根 Cargo.toml（quant1x-num，publish=false）与 rust-toolchain.toml（1.100.0 / Edition 2024）
  - src 按层拆分：scalar（N1）/ elementwise（N2）/ reduction（N3）/ window（N4）/ container（N6）
  - 自有 Float trait 覆盖 f32 / f64，零三方依赖；语义名与最小参数集对齐 NAME-MAP
  - tests/fixtures/read_rs 抽出 lib，根 crate 以 dev-dependency 复用 npz 读取
  - 新增 tests/conform.rs：读 129 个 fixture 逐值对拍，全部通过
  - 照搬 Go 临时基准口径：median 不排序、fill 连 Inf 填、maximum NaN 不传播、concat1d n×3
  - 文档：README / BUILDING §6.3 / PLAN M4 / num.md / AGENTS / CONTRIBUTING 同步
  - 验证：cargo test；cargo clippy --all-targets -- -D warnings；cargo fmt --check
  - 工单：#21
- feat[multi]：M6 数据管道（按主键覆盖 + 幂等）
  - Go io：MergeByKey / WriteByKey，已有键更新、新键追加、主键缺失/重复/浮点键拒绝
  - C++ csv：merge_by_key / write_csv_by_key，口径与 Go 一致，新增 5 个用例
  - Rust tests/io/rs 抽成 lib（csv_io），新增 num-csv-merge bin 与合并单测
  - 新增 tests/io/pipeline.py：Python 基线 + 增量 → 三门合并 → 值比较 + 幂等
  - 文档：io/README、tests/io/README、tests/README、BUILDING、PLAN（B5 已落地 / M6 完成）
  - 验证：go test ./io/；ctest --preset release-static（235/235）；roundtrip.py / pipeline.py 均 ALL PASS；cargo clippy -D warnings
  - 工单：#22
- feat[go]：M7 Go 工程侧（numctl 单二进制 + 数值统计）
  - 新增 cmd/numctl：csv roundtrip / merge / stats 三个子命令，CGO_ENABLED=0 静态编译
  - io 包新增 ParseSchema（name:f|i|b|s|t 简写），命令行与测试共用
  - stats 走 num.Sum/Mean/Std/Min/Max，跳过缺失行，空列与非数值列报错
  - 新增 cmd 单测：三个子命令、缺失值跳过、非数值列、用法错误
  - 文档：cmd/numctl/README、BUILDING §3.7、README、AGENTS、PLAN（G1 已落地 / M7 完成）
  - 验证：go test ./io/ ./cmd/numctl/ ./tests/...；CGO_ENABLED=0 go build；CLI merge 两次哈希一致
  - 工单：#23
- feat[multi]：M3 D3 编译产物分发（安装导出 + 版本从 tag 派生）
  - C++：cmake --install 导出 num_core 静态库、60 个公共头与 CMake 包配置
  - 包版本从精确匹配的 git tag 派生，未打 tag 为 0.0.0；源码不写版本常量
  - 新增 cmake/numConfig.cmake.in 与 cmake/README.md；INSTALL_INTERFACE 指向 include
  - Go：numctl 新增 version 子命令，读 runtime/debug.ReadBuildInfo
  - 新增 docs/RELEASE.md：产物矩阵、版本来源、安装与发版校验
  - 文档：BUILDING §6.2/§10、cmd/numctl/README、PLAN（D3 已落地 / M3 完成）
  - 验证：cmake --install 到临时前缀；ctest 235/235；go test ./io/ ./cmd/numctl/ ./tests/...
  - 工单：#24
- test[cpp]：新增 C++ 对拍（94 个样本覆盖）
  - 新增 tests/fixtures/conform_cpp，cmake 目标 num_fixture_conform + ctest fixtures_conform_cpp
  - 读 129 个 fixture，调 num_core 逐值比较：94 个通过，35 个因无实现跳过（27 语义）
  - npz 读取器补 floats / ints / bools / scalar 数值解码，供对拍复用
  - CPP-GAPS 增加对拍状态；num.md / PLAN / BUILDING / AGENTS / fixtures README 同步
  - ctest 235 → 236；go test ./io/ ./cmd/numctl/ ./tests/... 不回归
  - 工单：#25
- feat[cpp]：补齐滚动 min_periods 与 cumprod/布尔转换（129 全量对拍）
  - periods.h 增加 min_periods 与 v1_at；rolling 支持 partial window，负窗口改为判不可用
  - 新增 cumprod.h；bool_to_numeric 复用已有 type_bool.h，不再重复定义
  - num_fixture_conform 增加 rolling（ragged）/ rolling_apply / cumprod / bool_to_numeric 分派
  - 对拍结果 129/129，跳过 0；CPP-GAPS §0 更新，§1 只剩无 fixture 的转换族与 mat4mul
  - rolling_test 补 min=1/window/>window/逐位置窗口与负窗口新口径；extras 补 cumprod/布尔转换
  - ctest 243 → 245；文档、NAME-MAP、PLAN、BUILDING、AGENTS 同步
  - 工单：#27
- test[multi]：N6 线代与几何 fixture 扩展（139 个样本全量对拍）
  - 线代：新增 dot2d / dot2d1 / matmul / mat4mul / inverse 五个样本；C++ 新增 mat4mul.h，Rust 新增 src/matrix.rs
  - 几何：新增 slope / slope_to_degrees / degrees_to_slope / triangle_bevel / poly_val；Rust 新增 src/geometry.rs
  - Go / C++ / Rust 三侧 conform 分派同步；fixture 总数 129 → 139
  - 结果：num_fixture_conform 139/139；Rust conform checked 139；Go conform 全绿
  - 文档：linalg / geometry README、fixtures README、CPP-GAPS、NAME-MAP、num.md、PLAN
  - 验证：ctest 245/245；cargo clippy -D warnings / fmt；go test 全绿
  - 工单：#28 #29
- test[multi]：poly_fit fixture 与三侧对拍（140 个样本）
  - 新增 geometry/polyfit-f64：二次最小二乘，期望 [1,1,1]，容差 1e-10
  - Go num.PolyFit、C++ poly_fit 接入 conform；Rust src/geometry.rs 实现正规方程版本
  - 三侧对拍 140/140；ctest 245/245；cargo clippy / fmt 通过
  - 文档与 PLAN 计数 139 → 140
  - 工单：#30
- test[multi]：N1 转换族 fixture 与三侧对拍（151 个样本）
  - 新增 conversion/ 11 个样本：from_bool / from_int32 / from_int64 / from_float / to_bool / to_int32 /
    to_int64 / to_float32 / to_float64 / dtype2int
  - C++ 新增 conversions.h；Rust 新增 src/conversion.rs；Go/C++/Rust conform 同步
  - 三侧对拍 151/151；ctest 245/245；cargo clippy / fmt 通过
  - NAME-MAP cpp 列补转换符号；fixtures/CPP-GAPS/num.md/PLAN 计数同步
  - 记录 ToBool 的 NaN 口径差异（AVX2 与 Go 路径不一致，fixture 暂不含 NaN）
  - 工单：#31
- fix[go]：ToBool 的 AVX2 标量尾部把 NaN 判为 false
  - accel_avx2_amd64.s 的 ToBool_AVX2_F64/F32 标量尾部：SETNE 与 SETPS 取或，unordered 也置 true
  - 新增 TestToBoolNaNParity：0 / -0 / NaN / 2 / +Inf 的 f64 / f32 与 Go 路径对拍
  - to-bool-f64 fixture 恢复 NaN，三侧对拍按「NaN 为真」
  - 文档：conversion README、num.md 移除该差异记录
  - 验证：go test ./internal/functions/ ./tests/...；ctest 245/245；cargo test/clippy 通过
  - 工单：#32
- test[multi]：parse_freq / date_range fixture 与三侧对拍（157 个样本）
  - 新增 time/ 两个样本：parse_freq（D/2H/30min/500ms）与 date_range（4 点 12H）
  - 时间用 UTC 纳秒整数，conform 以 int64 精确比较
  - npz 读取器补 strings()（C++/Rust）；Rust 新增 src/time.rs
  - 三侧对拍 157/157；ctest 245/245；cargo clippy / fmt 通过
  - 文档与 PLAN 计数 155 → 157
  - 工单：#35
- docs[multi]：同步 M5/B3 进度（34 个公式）
  - PLAN：M5 标为进行中，B3 标为部分落地（34 个基础公式）
  - 对应 pandas 仓 0d87b2a 的 pandas-rust 骨架
- docs[multi]：同步 M5/B3 进度（38 个公式）
  - PLAN：B3 标为部分落地（38 个基础公式）
  - 对应 pandas 仓后续提交
- docs[multi]：同步 M5/B3 进度（40 个公式）
  - PLAN：B3 标为部分落地（40 个基础公式）
- docs[multi]：同步 M5/B3 进度（41 个公式）
  - PLAN：B3 标为部分落地（41 个基础公式）
- docs[multi]：同步 M5 进度（B3 41 / B2 5 个公式）
  - PLAN：B2 标为部分落地（ABS/REF/MA/EMA/SMA）
  - M5 进行中：B3 41 个、B2 首批 5 个公式
- docs[multi]：同步 M5 进度（B3 41 / B2 13 个公式）
  - PLAN：B2 标为部分落地（13 个基础公式）
- docs[multi]：同步 M5 进度（B3 41 / B2 22 个公式）
  - PLAN：B2 标为部分落地（22 个基础公式）
- docs[multi]：同步 M5 进度（B3 41 / B2 33 个公式）
  - PLAN：B2 标为部分落地（33 个基础公式）
- docs[multi]：同步 M5 跨语言 fixture 进度
  - PLAN：M5 注明首批 5 个公式已跨语言对拍（B2 33 / B3 41）
- docs[plan]：登记 Zig 公式族（B6）并更新 M5 状态
  - 批次表新增 B6（`pandas/zig/`，扩展线，不进交付主线）
  - 依赖边说明补 B6
  - M5 状态更新为 B3 41 / B2 33 / Zig 5，首批 5 个公式在四端同值对拍

  验证：
  - `zig test zig/formula_test.zig`（pandas 仓）通过
- docs[plan]：M5 公式族对拍扩到 11 个
  - B6 状态改为 11 个公式
  - M5 状态改为 11 个公式在 Go / C++ / Rust / Zig 四端同值对拍

  验证：
  - `zig test zig/formula_test.zig` 与 Go / C++ / Rust 三端 fixture 用例均通过（pandas 仓）
- docs[plan]：M5 公式族对拍扩到 19 个
  - B2 状态改为 35 个公式（补 HHVBARS / LLVBARS）
  - B6 状态改为 19 个公式
  - M5 状态改为 19 个公式在 Go / C++ / Rust / Zig 四端同值对拍

  验证：
  - 四端 fixture 用例均通过（pandas 仓）
- docs[plan]：M5 公式族对拍扩到 28 个
  - B6 状态改为 28 个公式
  - M5 状态改为 28 个公式在 Go / C++ / Rust / Zig 四端同值对拍

  验证：
  - 四端 fixture 用例均通过（pandas 仓）
- docs[plan]：M5 对拍扩到 34 个，登记 LAST 口径差异
  - B6 状态改为实现 35 个、34 个进四端对拍
  - M5 状态同步
  - 风险表新增 `LAST` 窗口不足口径不一（Go 填 1，C++ / Rust / Zig 取 NaN）

  验证：
  - 四端 fixture 用例均通过（pandas 仓）
- feat[cpp]：补齐向量距离族与 sincos，fixtures 160
  - 新增 `distance.h`：`distance` / `manhattan_distance` / `cosine_similarity`，
    顺序累加、长度不等抛 LengthMismatch（spec: x32/vek.go）
  - `trig.h` 补 `sincos`：两个输出与输入等长
  - fixture 增 `distance` / `manhattan_distance` / `cosine_similarity` 三行
    （`reduction` 组，NumPy 生成，157 → 160）
  - Rust crate 补同名三条函数（长度不等 panic，与 Go 的 checkEqualLength 一致）
  - Go / C++ / Rust 三端 conform 分派接入新语义；C++ 增 DistanceFamily / SinCosInto 两个用例
  - 文档：NAME-MAP 的 cpp 列补四行、CPP-GAPS 记 160 与余项、num.md / BUILDING / AGENTS 计数同步

  验证：
  - `go build ./...`、`go vet ./tests/...`、`go test ./tests/...` 通过（conform 160 个样本）
  - `ctest --preset release-static` 247/247 通过（conform 输出 conformed 160, skipped 0）
  - `cargo test` 通过（checked 160 fixtures）、`cargo fmt --check`、clippy 通过
  - `python tests/fixtures/gen/gen_fixtures.py` 重复执行 npz md5 一致
- docs[plan]：M5 公式族 35 个全部四端同值，LAST 口径收口
  - B6 状态改为「实现 35 个，全部入表」
  - M5 状态改为 35 个公式四端同值（余 B4 研究脚本未落地）
  - 风险表 `LAST` 行标记已解决：统一为 NaN

  验证：
  - 四端 fixture 用例均通过（pandas 仓，cases.csv 35 行）
- docs[contract]：NAME-MAP 补齐 rust 列并加校验
  - 112 行按 `src/*.rs` 的 `pub fn` 填上 Rust 符号（逗号分隔）；
    Rust 未实现的 22 行保留 `—`（整型 abs、sincos、periods、字符串解析、any 反射、avx2 开关等）
  - `tests/contract/name_map_test.go` 增 `TestNameMapRustSymbols`：rust 列每个符号都必须在
    `src/*.rs` 里出现 `pub fn`，改名或删除即失败
  - `tests/contract/README.md` 记 rust 列口径与新的失败类型

  验证：
  - `go test ./tests/contract/` 通过（含负向验证：写入不存在的符号会报错）
  - `go test ./tests/...` 通过
- docs[plan]：M8 特征 fixture 落地，M8 转进行中
  - B/G/M 表的 M1（特征 fixture）改为已落地：40 根 Bar、8 个特征列，Go / C++ / Rust 三端对拍
  - 批次表 M8 从「未开始」改为「进行中」，注明 ONNX 推理侧未接

  验证：
  - pandas 仓 `go test ./tests/features/`、ctest 3/3、`cargo test` 均通过
- chore[go]：清理 go vet 存量告警，支持面 vet 归零
  - 根包去掉 5 处 `panic` 之后的死 `return`（`type.go` ×2、`type_float64.go`、
    `type_integer.go`、`type_strings.go`），行为不变
  - `binary/bytes.go` 三处 `SliceHeader` 手工拼装改为 `unsafe.Slice`，语义等价且 vet 通过
  - `math32/exp.go` 删掉 `Underflow` 分支里重复的 `return 0`
  - 文档：AGENTS / BUILDING 的 vet 命令改为支持面包列表（`asm/` 除外），
    BUILDING §4.2 存量告警表收敛为仅剩 arm64 汇编声明问题，num.md §4.4 的 TODO 销账

  验证：
  - `go vet . ./binary/ ./math32/ ./internal/functions/ ./x32/ ./x64/ ./vectors/ ./kind/ ./io/ ./cmd/numctl/` 无输出
  - `go test`（同一批包 + `./tests/...`）通过
  - `gofmt -l .` 无输出
- docs[plan]：特征 fixture 扩到 11 列
  - M1 行状态由 8 个特征列改为 11 个（新增 wma10 / hhvbars20 / bias5）

  验证：
  - pandas 仓 `go test ./tests/features/`、ctest 3/3、`cargo test --test features` 通过
- docs[plan]：M8 补记冻结模型推理
  - M1 行状态补 `pred` 列（冻结模型，三端对拍）
  - M8 状态由「特征 fixture」改为「特征 fixture 与冻结模型推理」

  验证：
  - pandas 仓 `go test ./tests/features/`、ctest 3/3、`cargo test --test features` 通过
- docs[plan]：M8 记 pred_mlp 并登记 ONNX 运行时选型缺口
  - M1 行状态补 `pred_mlp`（两层小网络，三端对拍）
  - 风险表新增「ONNX 运行时未选型」，写明 C++ / Rust / Go 三条接入路径与共用动态库的建议

  验证：
  - pandas 仓 `go test ./tests/features/`、ctest 3/3、`cargo test --test features` 通过
- docs[plan]：公式族补到 39 个
  - B2 状态 35 → 39（补 AVEDEV / SLOPE / FORCAST / CONST）
  - B6 状态 35 → 39，仍全部入表
  - M5 状态同步为 39 个公式四端同值

  验证：
  - pandas 仓 `go test ./formula/`、ctest 3/3、`cargo test`、`zig test` 均通过
- docs[plan]：ONNX 模型已导出并复核
  - 风险表该行改为「三侧运行时未接」，注明 `mlp.onnx` 已入库、onnxruntime 与 `pred_mlp` 一致
  - M8 状态补「ONNX 模型已导出并复核，三侧运行时未接」

  验证：
  - pandas 仓 `python tests/features/onnx/export_mlp.py` 与既有三端特征用例均通过
- docs[plan]：新增两份待裁提案并接入 PLAN
  - `docs/proposals/`：提案目录与索引；正文写背景、候选方案、影响面与待裁问题
    - 0001：`.numb` 头部「dtype 码 1 字节」与码表 `f4`/`i8` 两字符写法冲突，
      推荐方案 A（2 字节 ASCII，`b`→`b1`，头部 8→9 字节），当前无实现故代价最低
    - 0002：Python spec 包布局。§3.2 同目录并列 + §3.1 根目录 `pyproject.toml`
      推出「根即包」，推荐 `package-dir = {num = "."}`；对比平铺 `py-modules` 与独立 `python/`
  - PLAN §5 的 Python 行改为指向提案 0002；新增 `.numb` 规范冲突行指向提案 0001
  - PLAN §6 补「需走 §9.2 的变更先写 RFC，结论回写正式文档」

  验证：
  - 纯文档改动，`go build ./...` 与 `go test ./tests/contract/` 不受影响
- feat[python]：落地 Python spec 首批 8 个语义（RFC 0002 方案 A）
  - 包布局按提案 0002 定案：仓库根即包，`pyproject.toml` 用 `packages=["num"]` +
    `package-dir={num="."}`；根目录 `__init__.py` 统一导出
  - 新增 `sum.py` / `mean.py` / `abs.py` / `dot.py` / `cumsum.py` / `stddev.py` /
    `covariance.py`：顺序累加、总体口径，空输入行为逐条写进 docstring
  - `tests/python/test_conform.py`：读 `tests/fixtures` 的 npz，按 `meta_semantic`
    分派 8 个语义、16 个样本逐值对拍（f32 / f64 都覆盖），另含空输入与长度不等的用例
  - 文档：CONTRIBUTING §3.1/§3.2 回写包边界结论，BUILDING 新增 §4.5 Python，
    AGENTS 补 Python 用例命令，提案 0002 标记已定案，PLAN 风险行改为分批判定
  - `.gitignore` 补 `__pycache__/` 与 `*.egg-info/`

  验证：
  - `python -m unittest discover -s tests/python -v` 4 个用例通过（16 个样本）
  - `pip install --no-deps --target <temp> .` 后可 `import num` 并算出正确结果
  - `go build ./...`、`go vet <支持面>` 仍通过（不影响既有语言）
- docs[contract]：NAME-MAP 填 python 列，8 行 authority 切到 python
  - `python` 列登记 `模块.函数`（8 行：abs / sum / mean / std / variance / covariance /
    cumsum / dot1d），这 8 行的 `authority` 由 go 改为 python
  - `name_map_test.go`：新增 `TestNameMapPythonSymbols` 校验「根目录 .py 存在且含 def 函数名(」；
    authority 允许 go / python，标 python 的行必须在 python 列有符号
  - 表头注释、`tests/contract/README.md`、PLAN 风险行同步

  验证：
  - `go test ./tests/contract/` 通过（含负向验证：写不存在的 python 符号会报错）
  - `python -m unittest discover -s tests/python` 通过（16 个样本）
  - `go test ./tests/...` 通过
- feat[multi]：.numb 二进制样本三端落地（RFC 0001 方案 A）
  - `docs/DATA-FORMAT.md` §3.2 定稿版本 2：头部 9 字节 + 8×ndim，dtype 码恒为 2 字节
    ASCII，bool 码由 `b` 改为 `b1`；版本 1 不兼容
  - 黄金样本 `tests/fixtures/numb/`：f8 向量 / f4 矩阵 / i8 向量 / b1 向量 / f8 标量 / f8 空维度，
    由 `gen_numb.py` 生成，重复执行逐字节一致
  - Go `io/numb.go`：Numb 结构 + Encode/Decode + 文件读写 + f8/f4/i8/b1 编解码，
    校验 magic / 版本 / dtype / 长度；`io/numb_test.go` 覆盖黄金样本、往返与 6 类非法输入
  - C++ `numb.h` + `numb_test.cpp`：同样的头部校验与编解码，5 个 gtest 用例（ctest 245 → 252）
  - Rust `src/numb.rs`（`pub mod numb`）+ `tests/numb.rs`：4 个用例
  - 文档：`io/README.md` 增 `.numb` 段，`tests/fixtures/numb/README.md`，提案 0001 标记已定案，
    PLAN 风险行改为已解决，AGENTS / BUILDING 用例数同步

  验证：
  - 三端读取同一批黄金样本、逐值一致，重新编码逐字节相同
  - `go test ./io/ ./tests/...`、`ctest --preset release-static`（252/252）、`cargo test` 全通过
  - `gofmt -l .`、`cargo fmt --check` 无输出；生成器重复执行 md5 一致
- feat[python]：spec 扩到 19 个语义（37 个样本）
  - 新增 `sqrt.py` / `maximum.py` / `minimum.py` / `max.py` / `min.py` / `argmax.py` /
    `argmin.py` / `count.py` / `median.py` / `shift.py` / `diff.py`
  - 逐条照抄 Go 口径：maximum/minimum 只在 `y` 更极端时覆盖（NaN 不传播）、
    median 不排序（偶数取两中位平均，长度 1 返回 0 的既有怪癖写进 docstring）、
    diff 方向为 `x[i-n] - x[i]`
  - `tests/python/test_conform.py` 派发扩展到 19 个语义、37 个样本，并补 maximum/minimum 的长度不等用例
  - `NAME-MAP.tsv` 这 11 行填 python 列并把 authority 切到 python（累计 19 行）
  - 文档：BUILDING §4.5、AGENTS 命令说明、PLAN 风险行同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（37 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：spec 扩到 34 个语义（57 个样本）
  - 新增 `arithmetics_add/sub/mul/div.py`（标量或等长序列右操作数）、
    `logic_equal.py`（equal / not_equal）、`logic.py`（gt / gte / lt / lte / logic_and /
    logic_or / logic_not）、`logic_all.py`、`logic_any.py`
  - `div` 按 IEEE 754 显式处理除零：`x/±0 → ±Inf`（符号相乘）、`0/0 → NaN`、`NaN/… → NaN`
  - 比较对 NaN 一律 False；逻辑按「非零为真」；`all` 空输入为 True、`any` 空输入为 False
  - `test_conform.py` 扩到 34 个语义、57 个样本
  - NAME-MAP 这 15 行填 python 列并切 authority（累计 34 行）
  - BUILDING §4.5 改按类别列语义，AGENTS / PLAN 计数同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（57 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：spec 扩到 44 个语义（73 个样本）
  - 新增 `where.py` / `align.py` / `repeat.py` / `zeros.py` / `decimals.py` /
    `type_dtype.py` / `type_bool.py` / `log.py`
  - 口径照抄 Go：`decimal` 用 trunc((v×10^(d+1)+half)/10)/10^d（半程远离零、NaN 当 0）、
    `is_nan` 把 ±Inf 也算缺失、`dtype2int` 向零截断、`log1p(-1) = -Inf`
  - `log1p` 对小于 -1 的输入返回 NaN，避免 Python 抛 ValueError
  - 对拍扩到 44 个语义、73 个样本；NAME-MAP 该 10 行切 authority=python（累计 44 行）
  - BUILDING §4.5 / AGENTS / PLAN 计数同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（73 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：spec 扩到 56 个语义（x32 向量算子）
  - 新增 `x32/` 包：`num.x32.vek` 对应 Go 的 `x32/vek.go`，一份实现承担 x32 / x64 两个宽度
    （Python 无 f32 / f64 之分，f32 样本按 fixture 容差比对；不另建 `num.x64`）
  - 覆盖 12 个算子：`neg` / `inv` / `prod` / `cumprod` / `quantile` / `norm` / `manhattan_norm` /
    `distance` / `manhattan_distance` / `cosine_similarity` / `logic_xor` / `none`
  - 口径：`inv` 按 IEEE 754 除零、`prod` 空输入 1.0、`quantile` 排序后按 `f=(n-1)q` 线性插值、
    `none` 空输入 True
  - `TestNameMapPythonSymbols` 支持多级模块路径（`x32.vek.norm` → `x32/vek.py`）
  - 对拍扩到 56 个语义、85 个样本；NAME-MAP 该 12 行切 authority=python（累计 56 行）
  - BUILDING §4.5 / AGENTS / PLAN 计数同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（85 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：spec 扩到 67 个语义（矩阵与等距序列）
  - 新增 `matrix.py`（concat1d / transpose2d / dot2d / dot2d1 / matmul / mat4mul / inverse）、
    `shape.py`、扩展 `range.py`（arange / linspace / range）
  - `inverse` 用 Gauss-Jordan，奇异矩阵抛 ValueError；矩阵统一用行列表表示，
    需要扁平形态时由调用方展平
  - `linspace` 的步长与 Go 一致：`(end-start)/(n-1)`，`endpoint=False` 时分母为 `n`
  - 对拍扩到 67 个语义、100 个样本（新增 flatten 处理嵌套结果）
  - NAME-MAP 该 11 行切 authority=python（累计 67 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（100 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：滚动族落 spec（69 个语义 / 107 个样本）
  - 新增 `rolling.py`：`rolling(x, window, min_periods=None)` 返回逐位置窗口，
    `rolling_apply` 对窗口调用归约、空窗口给 NaN
  - 口径与 Go 一致：窗口长度 `min(i+1, window[i])`；`min_periods` 缺省等于该位置的窗口长度，
    大于窗口长度时该位置为空；`window` 支持整数或逐位置序列
  - 对拍支持 `expected_flat` + `expected_lengths` 的参差样本（rolling 的 6 个 fixture）
  - NAME-MAP 的 rolling / rolling_apply 两行切 authority=python（累计 69 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（107 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：转换族落 spec（81 个语义 / 126 个样本）
  - `x32/vek.py` 补转换算子：`from_bool` / `from_int32` / `from_int64` / `from_float` /
    `to_bool` / `to_int32` / `to_int64` / `to_float32` / `to_float64` /
    `slice_float_to_int` / `slice_to_float64`
  - `type_dtype.py` 补 `type_default(dtype)`：浮点 NaN、整型 0、布尔 False
  - 口径：`to_int32` / `to_int64` 向零截断；`to_bool` 把 **NaN 也算真**（与 Go 汇编口径一致）；
    f32 相关转换用 `struct` 收窄，能复现 `1.5 → 1.5`、`0.1 → 0.100000001` 这类精度差
  - 对拍扩到 81 个语义、126 个样本（dispatch 按 expected 的 dtype 选目标宽度）
  - NAME-MAP 该 12 行切 authority=python（累计 81 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（126 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：几何与多项式落 spec（90 个语义 / 135 个样本）
  - 新增 `slope.py`（slope / slope_to_degrees / degrees_to_slope / triangle_bevel）、
    `cross.py`（严格上穿 1 / 下穿 -1，返回 (索引, 状态)）、`polynomial.py`（poly_fit 最小二乘 +
    poly_val Horner，系数按次数降序）、`fillna.py`（fill / fill_na，NaN 与 ±Inf 都算缺失）
  - `poly_fit` 用正规方程 + 高斯消元，奇异或 degree 超样本数抛 ValueError
  - 对拍 90 个语义、135 个样本；cross 的样本按 expected_x / expected_state 单独比对
  - NAME-MAP 该 9 行切 authority=python（累计 90 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（135 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：直线族落 spec（92 个语义 / 138 个样本）
  - 新增 `line.py`：`Line` 数据类（斜截式 + `equation()` 给出 A/B/C、`degrees()`、`y()`）、
    `calculate_line_equation`（两点定线）、`fit_line`（最小二乘，返回 (Line, 成功位)）
  - 失败口径照抄 Go：单点返回 `slope=0, intercept=y[0]` 且 success=False；
    x 全等（垂直线趋势，分母 < 1e-10）返回全 0 且 success=False
  - 对拍新增线族分支：a / b / c / degrees / success / probe 上的 y 逐项比对
  - NAME-MAP 两行切 authority=python（累计 92 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（138 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：日期族落 spec（94 个语义 / 140 个样本）
  - 新增 `freq.py`：`parse_freq` 把 Pandas 风格频率（`D` / `2H` / `30min` / `500ms` …）解析为纳秒，
    `date_range` 按纳秒时间戳等间隔生成
  - 单位表与 Go 一致：N/ns=1、U/us/µs=1e3、L/ms=1e6、S=1e9、T/min=60e9、H=3600e9、D=86400e9；
    前缀数字缺省 1，单位不识别抛 ValueError
  - 对拍 94 个语义、140 个样本；字符串样本按 `|S8` 解码后送入
  - NAME-MAP 两行切 authority=python（累计 94 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（140 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：清空 fixture 覆盖的最后一组语义（113 个 / 160 个样本）
  - `x32/vek.py` 补 ceil / floor / round（半程远离零）、sin / cos / exp / log / log2 / log10
    （非正数给 -Inf / NaN）、pow_float / pow_integer、find / gather / select / scatter
  - `zeros.py` 补 ones、`range.py` 补 range_float、`decimals.py` 补 change_rate / net_change_rate
  - 对数与三角函数按 fixture 的 f32 精度用 `to_float32` 收窄
  - 对拍 113 个语义、160 个样本；NAME-MAP 该 19 行切 authority=python（累计 113 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 通过（160 个样本）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- docs[contract]：登记 python 列「不适用」的语义与理由
  - NAME-MAP 的 note 列补 6 条说明：`abs_int` / `abs_float`（Python 无定宽整型、只有 f64）、
    `sincos`（原地双输出，Python 用两次调用表达）、`avx2_switch`（无运行期 SIMD 开关）、
    `periods`（由 rolling 的 window / min_periods 承担）、`point`（用元组 / Line 参数表达）
  - `tests/contract/README.md` 写明 python 列 `—` 的两种情形（未实现 / 不适用）都要在 note 里交代
  - PLAN 的 Python 风险行改为：有 fixture 的 113 个语义已全部切到 python，其余 21 行无 fixture 或不适用

  验证：
  - `go test ./tests/contract/` 通过
  - `python -m unittest discover -s tests/python`、`go test ./tests/...` 通过
- docs[plan]：Python spec 落地后的状态同步
  - num.md §1：Python 从「未落地」改为「已落地 113 个语义 / 160 个样本，authority 逐行标 python」，
    整包判定改为「Python 覆盖 fixture 子集、Rust 仅覆盖子集」
  - num.md 的「临时基准」改为按 authority 区分：标 python 的以 `.py` 为准，其余仍以 NumPy + Go 用例为准
  - tests/README.md 同步该口径；下一个里程碑改为「补无语义算子的 fixture 后继续切 authority」

  验证（本轮全量巡检）：
  - `go build ./...`、`go vet <支持面>` 无输出、`go test <支持面> ./tests/...` 通过
  - `ctest --preset release-static` 252/252、`cargo test` 全绿、`python -m unittest` 160 样本通过
  - pandas 仓 `python tests/run_all.py` 六步全 PASS
- feat[python]：正态分布表落 spec（117 个语义）
  - 新增 `ztable_data.py`（数据资产，由 `ztable_data.go` 提取，428 KB，勿手工编辑）
    与 `ztable.py`（find_percent / find_zscore / confidence_interval_to_zscore /
    zscore_to_confidence_interval）
  - `zscore_to_confidence_interval` 复刻 Go 的近似二分：比较器是 `int((z-a[i])*10000)` 的符号，
    且 Go 把 ±Inf / 溢出转 minInt64，这里用 `_go_int64` 显式模拟（否则 `int(inf)` 会抛 OverflowError）
  - 数据表 2 万项，故 `ztable` 不随 `import num` 加载，用 `from num import ztable`
  - 新增 `tests/python/test_ztable.py`：用 Go 侧探针值核对四个查询（
    find_percent 7 组、find_zscore 7 组、置信区间互查 7 + 8 组）
  - NAME-MAP 四项切 authority=python（累计 117 行）
  - BUILDING §4.5 / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 8 个用例通过（160 个 npz 样本 + ztable 探针）
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- docs[contract]：剩余 11 行的 python 缺位逐条给出理由
  - NAME-MAP 的 note 列补：`any_to_scalar` / `any2dtype`（Go 的 any 反射，C++/Rust 无型别擦除）、
    `parse_scalar` / `generic_parse` / `string_check`（字符串解析只有 Go 落地）、
    `slice_to_bool` / `slice_to_int` / `slice_to_float32` / `slice_to_string`（C++/Rust 对应逐元素 to_*，未接 fixture）、
    `peeks_and_valleys`（Go 侧空实现）、`rolling_window`（Python 用 rolling 参数表达）
  - PLAN 的 Python 风险行改为：117/134 已切 authority，余 17 行均有书面理由，优先级降为低

  验证：
  - `go test ./tests/contract/`、`python -m unittest discover -s tests/python`、`go test ./tests/...` 通过
- feat[python]：补齐 .numb 读写（与三端同格式）
  - 新增 `numb.py`：`.numb` v2 的 encode / decode 与 f8 / f4 / i8 / b1 取值接口，
    校验 magic、版本、dtype、ndim 与精确长度
  - 新增 `tests/python/test_numb.py`：读 `tests/fixtures/numb/` 的 6 个黄金样本逐值核对，
    重新编码要求逐字节一致，并覆盖 5 类非法输入
  - BUILDING §4.5 记该能力与 authority 现状

  验证：
  - `python -m unittest discover -s tests/python -v` 11 个用例通过
  - 四端现在都能读同一批 `.numb` 样本（Go / C++ / Rust / Python）
- feat[python]：字符串判据与解析族落 spec（119 个语义）
  - 新增 `type_strings.py`（is_empty / string_is_nan / string_is_true / string_is_false，
    真假文本**精确匹配**，不 trim）与 `type_generic.py`（parse_bool / int32 / int64 / float32 / float64）
  - 逐条对齐 Go 的 strconv 行为，并用 Go 探针核对 24 组输入：
    空串 → 整型 0 但浮点 **NaN**；`" 7 "` 解析失败（不 trim）；十六进制不认 `0x` 前缀
    （`"1f"`=31、`"0x1f"` 失败）；`"abc"`=2748（十六进制回退）；`"f"`=15；
    `parse_bool` 只认 strconv 的写法（不认 `yes` / `on` / 中文）
  - 新增 `tests/python/test_parse.py`（24 组真值表 + 判据用例）
  - NAME-MAP 的 parse_scalar / string_check 两行切 authority=python（累计 119 行）
  - BUILDING / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 13 个用例通过
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- feat[python]：切片转换落 spec（122 个语义）
  - 新增 `type_integer.py`（slice_to_int，向零截断）、`type_float32.py`（slice_to_float32，收窄到 f32），
    `type_bool.py` 补 `slice_to_bool`（非零为真）
  - 布尔输入按 1 / 0 处理，与 Go 的 SliceTo* 一致
  - 新增 `tests/python/test_slice_convert.py`：用 Go 探针值核对 4 组输入（f64 / i64 / bool）
  - NAME-MAP 的 slice_to_bool / slice_to_int / slice_to_float32 三行切 authority=python（累计 122 行）
  - `slice_to_string` 暂不接：Go 的 `%v` 浮点格式化（如 `0.0 → "0"`、大数转指数）与 Python 差异大，
    留待单独提案
  - BUILDING / AGENTS / PLAN 同步

  验证：
  - `python -m unittest discover -s tests/python -v` 15 个用例通过
  - `go test ./tests/contract/`、`go test ./tests/...` 通过
- docs[contrib]：记 temp/ 里 Go 探针会被 ./... 收进构建
  - 本轮把 Go 探针放在 `temp/tests/python/` 后，`go build ./...` 因同一目录多个 `main` 失败；
    探针已删除，`go build ./...` 与支持面 `go vet` 恢复通过
  - §3.6 补一条：探针用完即删或一目录只留一个，回归判定仍以 §4.1 的包列表为准
- docs[plan]：B4 研究脚本落地，M5 转已完成
  - B4 状态改为已落地：`pandas/scripts/factor_report.py` 产出 `tests/features/report.csv`，
    不 import 生产实现、不参与交付
  - M5 状态由「进行中」改为「已完成」：B3 41 / B2 39 / Zig 39 公式四端同值，B4 报告就位

  验证：
  - pandas 仓 `python tests/run_all.py` 六步全 PASS；`report.csv` 重复生成 md5 一致
- docs[plan]：M8 记 Rust 侧 ONNX 已接
  - 风险表改为「ONNX 运行时」：Rust 已用 `ort` + `load-dynamic` 跑通并复核，C++ / Go 缺头文件与导入库
  - M8 状态补「Rust 侧推理已接并复核，C++ / Go 待接」

  验证：
  - pandas 仓 `cargo test --test onnx`（设置 ORT_DYLIB_PATH）通过，`run_all.py` 六步 PASS
- docs[plan]：M8 的 C++/Go 卡点写到具体文件
  - 风险行写明：pip wheel 只带 dll，不带 `onnxruntime_c_api.h` 与导入库；`ort-sys` 是预生成 Rust 绑定、
    也没有 C 头，因此 C++/Go 只能等官方包或内网镜像
  - Rust 侧已接并并入 pandas 一键验收（可跳过）

  验证：
  - pandas 仓 `python tests/run_all.py`（不设 ORT_DYLIB_PATH）六步 PASS + SKIP
- docs[readme]：更新语言落地状态
  - Python 从「待落地」改为「已落地 spec，覆盖契约表 122/134 行」，并指向 BUILDING §4.5
  - C++ 描述补「向量距离 / 余弦」等新增算子
  - 补一段一致性口径：160 个 npz + `.numb` 黄金样本，`authority` 逐行标注
  - Go 版本徽章按 `go.mod` 修正为 1.27.3

  验证：纯文档改动
- docs[plan]：ONNX 风险行关联跟踪单 pandas#24
  - C++ / Go 接 ONNX 的阻塞条件、已核实的三条来源与验收标准写进 pandas#24（保持 open）
  - PLAN 该行注明跟踪单编号

  验证：纯文档改动
- docs[plan]：ONNX 三侧全部接通，风险行销账
  - 风险行改为已解决：SDK 走 NuGet `Microsoft.ML.OnnxRuntime`（含 include / lib / dll，不经 GitHub），
    C++ 走 CMake 选项、Go 走 cgo + 绝对路径加载；缺 SDK 时各自跳过
  - M8 状态：Rust / C++ / Go 三侧推理均接通并与 `pred_mlp` 逐值一致

  验证：
  - pandas 仓 ctest 4/4（含 onnx_fixture_test）、`go test -tags onnx` 通过、`run_all.py` 六步 PASS
- docs[plan]：M8 已完成，Rust 覆盖缺口销账
  - M8 状态改为已完成：特征 fixture + 冻结模型三端同值，`mlp.onnx` 经 onnxruntime 复核，
    Rust / C++ / Go 三侧推理均与 `pred_mlp` 逐值一致
  - 风险表：Rust 覆盖缺口标已解决（matrix / geometry / line / time 已补，160 fixture 全过）；
    重复实现风险补记 name_map_test 现在同时校验 go / rust / python 三列

  验证（全量巡检）：
  - num：`go build ./...`、支持面 `go vet`、`go test`（支持面 + tests）、ctest 252/252、
    `cargo test`、`python -m unittest`（160 样本 + ztable / 解析 / 切片探针）、`gofmt -l` 无输出
  - pandas：`python tests/run_all.py` 六步 PASS（ONNX 步骤因未设 ORT_DYLIB_PATH 而 SKIP）
- test[multi]：向量距离族补 f32 样本（163 个 fixture）
  - `gen_fixtures.py` 增 `distance-f32` / `manhattan_distance-f32` / `cosine_similarity-f32`
    三个样本（f32 输入与期望，容差 1e-6）
  - Go conform 按 `isF32` 走 `x32.Distance` / `ManhattanDistance` / `CosineSimilarity`，
    新增 `toF32` 辅助；C++ / Rust conform 同样按 f32 分支调用模板 / 泛型实现
  - Python 侧无需改：dispatch 读到的就是 f32 精度值，按 fixture 容差比对
  - 文档计数 160 → 163（BUILDING / PLAN / num.md / AGENTS / fixtures 三份 README）

  验证：
  - `go test ./tests/fixtures/conform/`、`ctest`（252/252）、`cargo test`（163 个 fixture）、
    `python -m unittest` 全通过
  - 生成器重复执行 npz md5 一致；gofmt 无输出
- test[cpp]：安装包冒烟（D3）
  - 新增 `tests/install/`：`smoke.py` 把 `build/release-static` 装到 `temp/install`，
    再用只依赖安装面的 `consumer/` 走 `find_package(num)` + `num::num_core`，构建运行并断言输出
  - 冒烟过程暴露两个下游必知前提，写进 `docs/RELEASE.md` §3.1 与 `tests/install/README.md`：
    1. `numConfig.cmake` 里有 `find_dependency(xtensor)`，消费方的 `CMAKE_PREFIX_PATH`
       要同时包含 num 安装前缀与 xtensor 的包目录（conan 在构建目录的 `generators/` 下）；
    2. MSVC 必须加 `/utf-8`：头文件含中文注释，中文 Windows 默认按 GBK 读会误解码，
       表现为 `type.h` 的 `C2146` / `C2181`。
  - BUILDING 的常用命令加一条冒烟入口

  验证：
  - `python tests/install/smoke.py` → PASS（消费方输出 `10 2.5`）
  - `go test ./tests/...`、`ctest --preset release-static`（252/252）不受影响
- docs[num.md]：§2 功能表按 NAME-MAP 填 python / rust 列并重算状态
  - 用脚本按「go 符号 → NAME-MAP 行」把 §2 的 python 列与 rust 列填上（49 行），
    再按四门必做语言是否齐全重算状态列：32 行已落地、13 行子集、18 行仍缺
  - 之前整表 python / rust 都是 `—`、状态一律「缺 python / rust」，与 README / PLAN / BUILDING
    讲的「Python 已落地 122 行」自相矛盾
  - 每次改动只动 §2 表内的 8 列，未触碰其它小节

  验证：
  - 脚本逐行检查 §2 共 63 行、每行 8 列，无结构破坏
  - 抽查：sum/mean/median/where/rolling/矩阵 等行的 python、rust 符号与 NAME-MAP 一致
- docs[modules]：清掉「Python 未落地」时代的措辞
  - `internal/functions/functions.md` / `math32/math32.md` / `x32/vek.md` / `x64/vek.md`：
    「临时基准」段改为按 `NAME-MAP` 的 `authority` 逐行说明；各自的 Python 行按实际状态改写
    （根包已落 → 部分落地；math32 走标准库 → 不适用；x32 有 `vek.py` → 部分落地；
    x64 与 x32 合并 → 不适用）
  - `CONTRIBUTING.md` §9.3：把「Python 未落地期间…」改为「authority 逐行标注」的现行机制，
    并写明切 authority 必须同时有 fixture 或探针对拍（现状 122 / 134 行）

  验证：
  - `grep "Python 未落地"` 全仓 Markdown 已清零（temp/ 与 CHANGELOG 除外）
  - `go test ./tests/contract/` 通过
- refactor[rust]：Rust 源码并入仓库根，去掉 src/ 语言目录
  按 CONTRIBUTING §3.2「同一功能同目录、同名不同后缀」重构：

  - `src/*.rs` 全部移到仓库根（与 `.go` / `.h` 平铺），`src/` 删除
  - `Cargo.toml` 的 `[lib] path` 改为 `lib.rs`；集成用例仍在根 `tests/` 下（`conform.rs` / `numb.rs`）
  - `tests/contract/name_map_test.go` 枚举 Rust 符号的目录从 `src/` 改为仓库根
  - 文档同步：num.md（两处）、tests/contract/README.md、docs/PLAN.md（B3 载点、M2 的推理侧入口）

  验证：
  - `go build ./...`、支持面 `go vet`、`go test ./tests/...` 通过
  - `cargo test`（163 fixture + numb）、`cargo fmt --check` 通过
  - ctest 252/252、`python -m unittest`（15 用例）通过
- docs[plan]：B2 载点改为 pandas/formula/*.h
  - C++ 公式实现与 `.go` 同目录，`pandas/cpp/` 只保留构建脚本与用例

  验证：
  - pandas 仓 `ctest` 4/4、`cargo test`、`zig test`、`run_all.py` 六步 PASS
- refactor[rust]：Rust 模块按 Go 源文件拆分
  - 12 个按族聚合的模块拆成 50 个与 Go 同名的 .rs，vek.rs 对应 x32/vek.go 与 x64/vek.go
  - Window 回到 window.rs，rolling/shift/diff 各自独立；跨文件调用改为显式 use
  - lib.rs 只保留 mod 与 pub use，不再承载业务代码
  - 公开符号前后一致：131 个 pub fn/struct/enum/trait 无增无减
  - 顺带修正 numb.rs 三处 chunks_exact_to_as_chunks（Rust 1.100 clippy）
  - 验证: cargo build；cargo test（163 个 fixture）；cargo fmt --check；cargo clippy --all-targets -- -D warnings
  - 工单: #63
- feat[zig]：落地 Zig 实现并对拍全部 fixture
  - 66 个模块：64 个与 Go 文件同名 + vek.zig（对应 x32/vek.go）与 value.zig（any 的 tagged union）
  - 覆盖 N1 ~ N6、几何/时间/穿越、字符串解析与转换、ztable 查表、AnyToSlice 与 ArgRelExtrema
  - num.zig 只做函数级重导出；lib 之外无聚合业务代码
  - 新增 tests/fixtures/read_zig.zig：读取 store 式 npz（zip + npy v1/v2）
  - num_fixture_test.zig 遍历 tests/fixtures，按 meta_semantic 分发并逐值对拍；163 / 163 通过
  - NAME-MAP 的 zig 列回填 134 / 134 行
  - 验证: zig test num_test.zig（13 个用例）；zig test num_fixture_test.zig（163 个样本）；zig fmt --check *.zig tests/fixtures/read_zig.zig
  - 工单: #64
- docs[multi]：多语言落地状态与样本数按实际代码校正
  - 按 NAME-MAP 实测更新覆盖数：Python 122 / C++ 132 / Rust 112 / Go 134 / Zig 134
  - Rust 改为按 Go 文件拆分的载点；Zig 从「未落地」改为 66 个模块、163 个样本全过
  - 样本数 160 → 163；清理「59 个功能行」「整包无 .py」「Python 侧尚未落地」等陈旧表述
  - NAME-MAP 的 zig 列回填 134 行，num.md 功能表同步
  - CONTRIBUTING §3.2 明确「每个已实现 .go 都要有同名 .rs / .zig / .h」与聚合文件只做声明
  - 验证: go test ./tests/contract/；文档口径与 cargo test / zig test / go build 结果一致
  - 工单: #62
- refactor[python]：Python spec 按 NumPy 模块归集
  - 源码迁入 num/ 包：core / linalg / polynomial / lib / ta / ztable / freq，根目录 50 个功能 .py、根 __init__.py 与 x32/vek.py 删除
  - canonical 名改用 NumPy 口径（var / greater / subtract / multiply / divide / dot / polyfit / take / compress 等），旧名在 num/__init__.py 保留一版别名，旧模块路径不保留
  - NAME-MAP 的 python 列改为相对 num/ 的模块路径；新增 tests/python/test_contract.py 逐项校验 122 个符号可导入
  - pyproject 改用 packages.find；从仓库根直接 import num，不再把父目录放进 sys.path，且 import num 不加载 ztable 数据表
  - 提案 0003 落地，0002 的布局部分标记为被取代；CONTRIBUTING §3.1 / §3.2、BUILDING、AGENTS、num.md 同步
  - 验证：python -m unittest discover -s tests/python（163 个 npz）、go test ./tests/contract/、go build ./...、cargo test、zig test、ctest --preset release-static
  - 工单：#65
- fix[python+cpp+rust+go+zig]：median 采纳 NumPy 语义
  - 口径改为先排序再取中位数：空输入 NaN、单元素返回其本身、任一 NaN 传播
  - Python num/core.py、Go num.Median、C++ num::median、Rust median、Zig median 同步；Zig 需要排序缓冲区，签名增加 allocator（与同模块 quantile 一致）
  - fixture 由 163 增至 165：median-unsorted-f64 改名 median-basic-f64 并按 NumPy 期望重算，median-even-f64 重算，新增单元素与 NaN 用例
  - NAME-MAP 的 median 行 note、num.md §5、提案 0004 §2.1 与相关文档同步；x32/x64 的 TopK 路径与空输入 panic 不在本批
  - 验证：python -m unittest discover -s tests/python、go test ./tests/contract/ ./tests/fixtures/conform/ ./internal/functions/ ./x32/ ./x64/、cargo test + clippy + fmt --check、zig test num_test.zig / num_fixture_test.zig、ctest --preset release-static（253 项）
  - 工单：#66
- refactor[python]：撤销 num/ 子包布局，Python 源码回到仓库根
  - 根目录 .py 与同名 .go / .h / .rs / .zig 恢复平铺，删除 num/ 与 tests/python/test_contract.py
  - pyproject 回到 packages = ["num"] + package-dir = { num = "." }，测试恢复「父目录进 sys.path」的导入方式
  - NAME-MAP 的 python 列回到根模块路径（如 median.median、matrix.transpose2d），name_map_test.go 恢复根路径校验
  - CONTRIBUTING §3.2 增补：任何语言不得在仓库根另建以包名命名的子目录（否则 Go 导入路径变成 github.com/quant1x/num/num）
  - 提案 0003 标记为已撤销，0004 的 median 结论保留并指向根目录 median.py；median 的 NumPy 口径与 165 个 fixture 不变
  - 验证：python -m unittest discover -s tests/python（15 个用例 / 165 个 npz）、go test ./tests/contract/、go build ./...、cargo test、zig test num_fixture_test.zig、ctest --preset release-static（253 项）
  - 工单：#67
- chore[python]：引入 ruff 静态检查并清零告警
  - 新增根目录 ruff.toml：沿用默认规则集并补开 A001 / E402，忽略 I001 / RUF022（导入与 __all__ 按语义分组）
  - 修复 37 项告警：typing.List 改 list、subprocess.run 显式 check=False、去掉 int(math.trunc()) 的冗余转换、import 别名改 from 形式、maximum / minimum 改内建 max / min、decimals 分支改 max(digits, 0)
  - 有意保留的写法补带理由的 noqa：max.py / min.py 的循环避免递归，median.py 的 value != value 是 NaN 判定
  - 文档登记命令：num.md §4.4、BUILDING.md 静态检查段、AGENTS.md 常用命令
  - 验证：python -m ruff check .（All checks passed）、python -m unittest discover -s tests/python（15 个用例 / 165 个 npz）、maximum / minimum 的 NaN 口径与 decimal / 类型转换逐值复核
  - 工单：#68
- chore[mutil]: 更新rust工具链版本到1.100.1
- refactor[python+cpp+rust+go+zig]：按功能族归并源码，补齐 arm64 NEON 与三语言向量化
  - 归并粒度统一成功能族：Go 64→21 个实现文件、Python 43→20 个模块、Rust 53→21 个模块、
    C++ 74→23 个头文件（用例 26→18）、Zig 67→24 个模块；族名与族边界跨语言对位，
    CONTRIBUTING §3.2 同步改成「同族同名、族内语义共用一个文件」，§3.8 的 C++ 例子同步
  - arm64 补齐：internal/functions 新增布尔归约（All/Any/None/Count）、Range 与 14 个类型转换的
    NEON 内核，arm64 侧不再有 Xxx_Go 兜底（只剩 CumSum/CumProd——amd64 的 .s 本身就是标量循环）
  - 向量化下沉：Rust 新增 simd.rs（amd64 AVX2+FMA 运行期分派、arm64 NEON），接管四则运算、求和、
    点积、平方差/绝对差/绝对值和，norm/distance/manhattan/cosine 都经它下发；C++ 的 sum/stddev/
    norm/distance/dot1d 改走 xt::sum(expr, immediate) 由 xsimd 求值；Zig 用内建 @Vector 做整块运算与归约
  - 语义一致性：块大小 f64×4 / f32×8 与 Go 一致，尾部按标量补齐；归约改成分块累加（与 Sum_AVX2 同口径，
    不与 Sum_Go 的逐元素顺序一致），容差口径沿用 NumPy fixtures；NAME-MAP.tsv 与 num.md 的 python 列
    同步到族模块名
  - 验证：go test ./ ./internal/functions/；GOARCH=arm64 交叉编译后经 qemu 跑 internal/functions /
    math32 / x32 / x64 / vectors / io / binary / cmd/numctl；cargo test + clippy -D warnings +
    fmt --check + cargo check --target aarch64-unknown-linux-gnu；ctest --preset release-static（253 项）；
    zig test num_test.zig（14 项）+ num_fixture_test.zig（165 fixture）+ zig fmt --check；
    ruff check . + python -m unittest discover -s tests/python（15 项）
  - 遗留：math32 的 TestCos 在 arm64 上与 amd64 差 3 ulp（FMA 融合，已记入 math32.md TODO）；
    C++/Rust/Zig 的顺序算法（cumsum / median / 矩阵求逆 / 三角与指数对数）仍是标量
- test[multi]：补齐五门语言的 fixture 对拍入口并收紧覆盖断言
  - 新增 tests/conform_all.py：一条命令跑完 python / go / cpp / rust / zig 的 fixture 对拍并汇总，
    缺工具链记 SKIP（不算通过），任一门失败则退出码非 0；支持 --only 与 --list
  - 覆盖断言由「下限」改成「全量」：test_conform.py 的 covered >= 160 改成 covered == len(paths)，
    conform.rs 的 count > 0 改成 count == paths.len()，新增 fixture 漏接分派时用例会失败
  - tests/README.md 补「对拍口径」表（五门入口、覆盖判据、容差规则与统一入口）；
    BUILDING.md §7 由「Go 用 …、Rust 用 …」补成五门齐列，并写明「跳过即失败」
  - 验证：python tests/conform_all.py（5 suites: 5 passed, 0 failed, 0 skipped，五门各 165 个样本）；
    python -m ruff check .；cargo fmt --check；cargo test --test conform
  - 工单: #70
- refactor[go]：基准循环统一改用 b.Loop()
  - support 面 233 处 `for x := 0; x < b.N; x++` 改为 `for b.Loop()`；循环变量在体内被引用的
    rolling_test.go 保留计数器形式 `for i := 0; b.Loop(); i++`
  - internal/functions/matrix_test.go 的 4 处 `b.Run(fmt.Sprintf("字面量"), ...)` 去掉冗余格式化
  - 基准名称、输入规模与断言均未改动
  - 验证：go vet ./...；gofmt -l；go test ./...；go test ./internal/functions/ -bench BenchmarkSumProd -benchtime 10x
  - 工单: #72
- refactor[multi]：移除 asm/ 实验目录并同步规范与构建文档
  - 删除 asm/（c2goasm / asm2plan9s 的 fork、cgocmp 对照、demo 与 C 源码样例，共 76 个文件）：
    两个工具早已停止维护，目录不属于交付面，却让 go test ./... / go vet ./... 长期带红
  - CONTRIBUTING §3.7 从「asm/ 实验目录」改为「不随仓提供汇编工具链」：工具不 vendor 进仓，
    重生成 amd64 汇编在仓外按 BUILDING §5.2 跑；章节号保留，锚点不断链
  - AGENTS.md 硬约束 #21 同义改写，命令行的「（asm/ 除外）」删掉
  - BUILDING.md：§2.2 编译范围注释、§3.3 改成「汇编工具链」、§4.1 静态检查注释、§4.2 重写
    （原 asm 用例失败与 unsafe.Pointer 告警随目录消失）、§5.2 工具链来源、§5.4 改为历史结论、
    §9 FAQ 删两条、§10 附录删 asm/README.md
  - README.md 依赖表删除 asm2plan9s / c2goasm 两行
  - 验证：go build ./...；go test ./...（无 FAIL）；go vet ./...（干净，不再需要排除 asm 的包列表）
  - 工单: #71
- fix[multi]：修正负零与整数除法用例，建立 pyright 基线
  - Go 的 `-0.0` 是无类型常量（`0.0` 取负仍是 `0`），转成浮点得到 +0.0：accel_parity_test.go 与
    io/numb_test.go 里的负零因此形同虚设。改用 `math.Copysign(0, -1)`，并把 .numb 往返断言从
    「带符号位就失败」改成「必须保留符号位」——改完仍通过，说明格式本来就保符号
  - math32/all_test.go 的 vfpowSC 用 `-1 / 2` / `1 / 2` 表示 ±0.5，无类型整数常量相除得 0，
    这两条与 `{0, Inf(±1)}` 重复；改成显式 `±0.5`，TestPow 仍通过
  - math32/exp_arm64.s 的 Exp / Exp2 帧大小沿用 float64 的 16，arm64 下 go vet 报
    `wrong argument size 16; expected 12`；按实参 4 + 返回值 4 修正为 `$0-12`，两个目标都干净
  - 新增 pyrightconfig.json（排除 temp/、build/、conanfile.py，extraPaths 指向包的父目录），
    ruff.toml 显式排除 temp/，gen_fixtures.py 补 np.array 包装，arithmetics.py 显式拒绝 bool 操作数
  - 验证：go vet ./...；GOARCH=arm64 go vet ./math32/；go test ./...；ruff check .；pyright（0 问题）
  - 工单: #73
- release version 0.8.10

## [0.8.9] - 2026-11-17
### Changed
- fix[c++]：shift 拒绝非 int 的算术常量
  - shift.h 加 deleted 重载（enable_if 限定为算术类型且非 int），0.5 / 1u / 1L 等在编译期报 C2280，不再被隐式截断成 0
  - Vector<DType> 逐元素重载不受影响：不是算术类型，被 enable_if 排除
  - 与 Go 侧入口收敛（int / []DType，其余 ErrInvalidWindow）对应
  - ndarray_test.cpp 删掉「Go 的 v3Shift 在 n == 0 返回全零数组」的错误注释
  - num.md §2 补 C++ 侧编译期拒绝的口径，§5 该待办出表

  关联 #15

  验证：
  - cl /std:c++20 /Zs /W4 探针：shift(s, 1) / shift(s, 0) / shift(s, Vector<DType>) 通过，shift(s, 0.5) 报 C2280
  - cmake --build --preset release-static
  - ctest --preset release-static（221/221）
  - temp/cpp/hygiene/check.ps1（59 headers, 0 error, 0 warning）
- release version 0.8.9

## [0.8.8] - 2026-11-17
### Changed
- fix[go]：Shift 的窗口参数收敛为 int 与 []DType
  - 入口只接受 int（常量位移）与 []DType（逐位置位移，DType 即 float64），其余类型 panic ErrInvalidWindow，与 C++ 的 int / Vector<DType> 两个重载对齐
  - 原先 0.5 / NaN / int32 / []int / Periods 分别落到隐式截断或越界 panic，现在统一为明确的窗口错误
  - v3Shift 的 m == 0 分支在收敛后不可达，删除以免被读成"仍支持小数常量"
  - 用例补 int-zero / dtype-series-zero 与 TestShiftInvalidWindow（10 种非法入参）
  - num.md §2 回写口径，§5 换登 C++ 侧隐式截断；shift.h 注释同步

  关联 #15

  验证：
  - go test .
  - go build ./...
  - gofmt -l shift.go shift_test.go（无输出）
  - ctest --preset release-static（221/221）
- release version 0.8.8

## [0.8.7] - 2026-11-17
### Changed
- feat[c++]：移植正态分布表
  - ztable_data.h / ztable_data.cpp：ztable_data.go 的两张 10000 项表逐值转写（最短往返字面量，
    math.Inf(-1) 记为 -std::numeric_limits<f64>::infinity()）。头文件只放声明，定义落在一个编译
    单元，避免每个包含方都背一份 20000 个浮点字面量
  - ztable.h：find_percent（percent_to_zscore 上取下界，Go 的 sort.SearchFloat64s）、find_zscore、
    confidence_interval_to_zscore（索引按 int(percent × 10000) % 10000 取模）、
    zscore_to_confidence_interval（Go 的 sort.Find + 未命中退一格）
  - Go 的 float→int 越界由实现决定（amd64 得 MinInt64，按负数比较），C++ 侧不触发该转换，
    用 detail::scaled_compare 折成同一口径；下标越界抛 RangeError（Go 侧是 panic）
  - ztable_test.cpp：期望值全部取自 Go 侧 ztable_test.go 的实际输出，另加表首尾、取模回绕、
    负入参抛错与 percent_to_zscore 单调性扫描
  - CMakeLists.txt 登记头文件、编译单元与用例

  验证：
  - cmake --build --preset release-static 通过
  - ctest --preset release-static → 100% tests passed out of 164（新增 8 条）
  - 表值抽样与 ztable_data.go 逐值相等：percent_to_zscore[0] = -6.637991575671451e-17、
    [5000] = 0.674489995531578、z_table[0] = -inf、[9999] = 3.71903027479015
- fix[c++]：求逆的增广矩阵未初始化
  现象：Inverse.TwoByTwo 与 PolyFit.IncreasingReversesCoefficients 偶发失败（十次里约一次），
  差值随堆内容漂移，量级从 1e-1 到 1e60。

  根因：xt::xtensor 的 from_shape 只分配、不初始化（Go 的 make 是零值）。inverse() 的 n×2n 增广
  矩阵右半只写了对角线，非对角位置吃的是堆上的残留值。探针证据：先把同尺寸内存写成 1.2345e300
  再释放，随后 from_shape 的 64×64 矩阵 4096/4096 个元素全非零。

  修法：
  - inverse() 把增广矩阵右半逐格写满（(i == j) ? 1.0 : 0.0）
  - matrix_test.cpp 的 IdentityStaysIdentity 原来只写对角线，补 fill(0.0)
  - type.h 在 Vector / Matrix 定义旁写明容器约定：from_shape 不清零，创建后必须写满或先 fill(T{})
  - 逐个核对其余 from_shape 调用点（align / log / logic / logic_equal / peak_finding / pow /
    range / repeat / rolling / shift / slope / where / dot / polynomial 与全部用例），只有上述两处
    存在"只填一部分"

  同时把 matmul 从 detail 提到 num 层：Go 的 Dot 与 Dot_v1 逐字相同、就是这份语义，只保留一个
  导出符号；polynomial.h 与 matrix_test.cpp 的引用同步。

  验证：
  - 同一工作树上全量用例连跑 10 次：修复前 9 次通过，修复后 10 次全通过
  - ctest --preset release-static → 100% tests passed out of 171（含同批的二维点积用例）
- feat[c++]：移植二维点积族
  - dot2d（Go 的 Dot2D）：行数取**左矩阵的列数**、列数取右矩阵的列数，结果
    min(a.cols, b.cols) × b.cols，累加上界是 a.cols —— 3×2 的 a 只会用到前 2 行，口径照抄不"修正"
  - dot2d_v1（Go 的 Dot2D_V1）：两矩阵各取右下 3×3 再相乘（Go 的 __align_go）
  - dot2d1（Go 的 Dot2D1）：矩阵乘向量，要求 a.cols == b.size()；Go 的 Dot2D1_v2 结果与之相同
    （只多几行调试打印），不另设符号
  - Go 的 Dot / Dot_v1 即 matrix.h 的 matmul（逐字相同）；__dot2d_go / __align_go 是内部辅助，不导出
  - 越界在 Go 是 panic、C++ 抛 LengthMismatch；Go 侧 fmt.Println 的调试输出不照搬
  - dot_test.cpp 增补 7 条用例：方阵相乘、行数取左矩阵列数的口径、行数不足抛错、右下 3×3 块、
    矩阵乘向量及其长度校验

  验证：
  - cmake --build --preset release-static 通过
  - ctest --preset release-static → 100% tests passed out of 171（新增 7 条）
  - 同一工作树连跑全量用例 10 次全通过
- docs：同步正态分布表与二维点积的落地状态
  - num.md：点积行补上 matmul / dot2d / dot2d_v1 / dot2d1，正态分布分位与置信区间换算两行补上
    c++ 符号（功能行 51 → 53）；用例表 18 个文件 / 156 条 → 19 个文件 / 171 条
  - num.md §5 TODO：去掉「二维点积族」「正态分布表」，剩余口径写明 AnyTo* 属 any 反射不移植、
    Parse* / SliceTo* 可移植
  - CONTRIBUTING.md / BUILDING.md / AGENTS.md 的功能行与用例计数同步

  验证：
  - ctest --preset release-static → 100% tests passed out of 171
  - 四个文档均为 UTF-8 无 BOM、LF、末尾单个换行
- feat[c++]：移植类型转换族
  - type_strings.h：字符串判据与格式化（to_string / parse_float64 / is_number 等）
  - type_bool.h：bool 词表、to_bool 与 parse_bool
  - type_integer.h / type_int32.h / type_int64.h / type_float32.h / type_float64.h：数值解析与数值切片转换
  - type_generic.h：generic_parse<T>，对齐 Go 的 GenericParse[T]（浮点先按 f64 解析再收窄、整型经 f64 取整后按目标宽度截断）
  - builtin.h：ignore_parse_exceptions 等共用小工具
  - 用例按语义族分别落 type_strings_test.cpp / type_bool_test.cpp / type_integer_test.cpp / type_generic_test.cpp
  - CMakeLists.txt 在 num_core 与 num_cpp_tests 中逐文件登记

  不移植的 Go 特有机制：AnyToGeneric 的反射分派、AnyToSlice、CheckoutRawType、ExtractValueFromPointer。

  验证：
  - cmake --build --preset release-static
  - ctest --preset release-static（221/221 通过）
- docs：同步类型转换族的落地状态
  - num.md：功能表补类型转换族（59 个功能行），TODO 收敛为只剩 PeeksAndValleys 与 Go 侧反射机制
  - CONTRIBUTING.md：用例文件计数 19 → 23，补四个类型转换用例文件
  - BUILDING.md / AGENTS.md：ctest 用例计数 171 → 221

  验证：
  - ctest --preset release-static（221/221 通过）
- docs：同步类型转换族落地状态与 shift 定案
  - §2 字符串解析行补 generic_parse（GenericParse 已移植，不再是缺口）
  - §4.4 根头文件数 43 → 59，实测 59 headers / 0 error / 0 warning
  - §5 Median 条目作废「C++ 暂不移植」：median.h 已逐行照抄 Go
  - 回写 #14 定案：shift(s, 0) 返回原序列，diff(s, 0) 全 0；Go 侧待修

  验证：
  - temp/cpp/hygiene/check.ps1（59 个头各自单独成 TU 编译，0 error / 0 warning）
- fix[go]：shift 的小数常量位移返回未写入切片
  - v3Shift 常量分支只写了 n > 0 与 n < 0 两段，0 < |N| < 1 时 int(N) 截断为 0，两段都不命中，返回刚分配、从未写入的 d（全默认值）
  - 常量分支补 m == 0 提前返回原序列副本；n == 0 走的是非常量分支，本就正确
  - 口径收敛为 |n| < 1（含 0）返回原序列，与 C++ shift(s, 0) 一致
  - 用例补 float64-zero / float64-fraction-0.5 / float64-fraction-negative-0.5
  - shift.h 注释纠错：原文断言 Go 在 n == 0 返回全零，实测不成立
  - num.md §5 登记新发现：常量 NaN 在 int(NaN) 溢出后越界 panic

  关联 #14

  验证：
  - go test .（新增 3 条子用例通过）
  - ctest --preset release-static（221/221）
  - gofmt -l shift.go shift_test.go（无输出）
- release version 0.8.7

## [0.8.6] - 2026-11-17
### Changed
- feat[c++]: 新增 C++ 生产实现（xtensor + xsimd / cmake + conan2 / 扁平目录）
  - 构建链路：conanfile.py 取 xtensor 0.27.1（带 xsimd 13.2.0）与 gtest 1.18.0（test_requires）；CMake ≥3.30 + C++20，MSVC v143 统一 /MT 与 /utf-8，基线不符在配置期 FATAL_ERROR；预设 release-static / debug-static，conan 的预设台账收进各自 build/<配置>/generators/，避免两套构建目录的 conan-default 同名冲突
  - 目录形态：42 个 C++ 源文件平铺仓库根，与同语义的 .go 同名词干（sum.go ↔ sum.h），不设 include/ 与 src/；num_core 为静态库，模板承载实现、仅 decimals.cpp 落编译单元
  - 第一批算子：算术（abs/sqrt/pow/add/sub/mul/div/maximum/minimum）、归约（sum/mean/max/min/argmax/argmin/count/stddev/variance/covariance/cumsum）、逻辑比较（gt/gte/lt/lte/equal/not_equal/all/any/logic_and/logic_or/logic_not）、构造与整形（zeros/ones/repeat/range/arange/linspace/align/where/shift/diff）、舍入（decimal/change_rate/net_change_rate）
  - 第二批算子：log1p/expm1、fill/fill_na、dot1d、cross（LinerTrend/TrendState）、arg_rel_extrema、slope 族与 Line/FitLine/Point/DataPoint
  - 口径：浮点缺失值统一 NaN；length 不齐按"最长"或"第一个操作数"两种分别复刻 Go；maximum/minimum 遇 NaN 保持原值；diff 方向为 s[i-n]-s[i]；语言约束导致 Std→stddev、And/Or/Not→logic_and/logic_or/logic_not
  - 文档同批：CONTRIBUTING 新增 §3.8（C++ 单层扁平，不建 x32/x64/internal/functions 对应文件）并更新 §1/§2.1/§2.2/§2.3/§3.1/§3.2/§6.4；num.md 补 c++ 列（41 个功能行）、测试与 §5 TODO；BUILDING 补落地表/§1.1/§1.2/§3.4/§3.5 C++ 目标/§4.1/§6.2 构建章节/§9 排障；AGENTS 补硬约束 22/23 与 C++ 命令；README 补能力清单与依赖表；functions.md、x32|x64/vek.md 说明 C++ 不设该层
  - 验证：cmake --build --preset release-static 与 debug-static 均 0 error / 0 warning（/W4）；ctest --preset release-static 与 debug-static 均 111/111 通过；41 个根头文件各自单独成 TU 用 cl /Zs /W4 编译，0 error / 0 warning；编码自查 UTF-8 无 BOM、LF、末尾换行
- feat[c++]: 补滑动窗口族（rolling / rolling_apply / periods / window）
  - rolling.h：第 i 格取 [i + 1 - n, i + 1)；n 为 NaN、n > i + 1、n == 0 都是空窗口（长度 0 容器占位，不补值），n 为负抛 RangeError
  - periods.h：Periods（序列 + 越界常量，at / is_const）与 Window（at / is_const）+ rolling_window；Go 的 AnyToPeriod / Any2Window 靠 any 分派，C++ 由构造函数承担
  - 两条路径的越界口径照抄不统一：rolling(<逐位置序列>) 走 AnyToSlice 对齐补 NaN，rolling_apply(<逐位置序列>) 走 AnyToPeriod、越界是常量 0（回调拿到空 block）
  - 回调形参 (f64 n, const Vector<T> &block)：Go 传子切片视图，C++ 传副本（值语义，避免回调持有调用方内存的引用）
  - min_period 未接线：Go 的 Rolling 第三个可变参数被丢弃、实际走 Periods.v0At，而 README 写着"提供即启用"；C++ 不设该形参、不引入不生效的 Min 字段，缺口与待定案口径登记在 num.md §5 TODO
  - 用例：rolling_test.cpp 9 条（常量 / 逐位置 / 0 与负窗口 / 回调三形态 / Periods 与 Window 的 at、is_const）
  - 文档同批：num.md §2 三行与 §1/§4.1/§4.4/§5；CONTRIBUTING §1/§2.3、BUILDING 落地表与目标表与跑法、AGENTS 命令、README 能力清单
  - 验证：ctest --preset release-static 与 debug-static 均 120/120；两套配置 0 error / 0 warning（/W4）；43 个根头文件各自单独成 TU 经 cl /Zs /W4 编译 0 error / 0 warning

  Closes #13
- refactor[c++]：头文件相互引用改为相对包含
  - 42 个头文件、67 处 `#include <num/xxx.h>` 统一改为 `#include "xxx.h"`
  - C++ 侧单层扁平、没有 include/ 这一层，`<num/>` 前缀只多出一层包含根（必须额外 -I 仓库父目录），
    换目录即整体失效；相对包含与同目录 .go 的布局一致
  - 只碰 include 行，未触及任何实现

  验证：
  - g++ -std=c++20 仅用 -I . 即可编译通过，不再需要 -I 仓库父目录
  - 全仓 *.h 内已无 `#include <num/`
  - UTF-8 无 BOM、LF、末尾单个换行；每个文件改动 1~3 行
- feat[c++]：移植 shape / matrix / polynomial / median / freq
  - shape.h：shape(Vector) 返回 {长度, 0}、shape(Matrix) 返回 {行, 列}；Go 依赖 any 分派的标量 (0,0)
    与非法 (-1,-1) 两条分支在 C++ 没有对应类型，不适用
  - matrix.h：concat1d / transpose2d / inverse / detail::matmul；求逆走 Gauss-Jordan，不做主元搜索
    （奇异矩阵得到 Inf/NaN 而不报错，与 Go 一致）
  - polynomial.h：poly_fit 走正规方程 XTX⁻¹XT y（系数默认按幂次降序，increasing 改升序）、
    poly_val 走 Horner
  - median.h：median，空序列 NaN、单元素返回 0、不排序（按入参顺序取中点下标）
  - freq.h：parse_freq / date_range，单位表与 Go 的 switch 逐条对应且大小写敏感
  - 非法输入按 CONTRIBUTING §3.8 换成异常：RangeError / EmptyInput / LengthMismatch / DomainError
  - 新增 median / freq / shape / matrix / polynomial 五个用例文件，并在 CMakeLists.txt 的 num_core
    与 num_cpp_tests 两处显式登记

  验证：
  - cmake --build --preset release-static 通过
  - ctest --preset release-static → 100% tests passed out of 156（原 120，新增 36 条）
  - poly_fit 与 numpy.polyfit 文档示例逐位一致：0.08703704 -0.81349206 1.69312169 -0.03968254
  - 记录一处数值事实：deg=3 且 increasing=true 时正规方程病态、MSVC 下系数发散，用例改用条件良好的
    deg=1 验倒序关系，头注释写明高次拟合的稳定性由调用方负责（与 Go 同）
- chore[c++]：为编辑器提供 clangd 编译数据库
  - CMakePresets.json 新增 ninja-compile-db 预设：Ninja 生成器 + CMAKE_EXPORT_COMPILE_COMMANDS=ON，
    复用 build/release-static/generators 的 conan 配置文件；不套 conan_toolchain.cmake，因为它固化了
    CMAKE_GENERATOR_PLATFORM=x64，Ninja 直接报 "does not support platform specification"
  - CMAKE_CXX_SCAN_FOR_MODULES=OFF：否则编译命令末尾多出 @*.obj.modmap，clangd 读不了这个响应文件
  - 新增仓库根 .clangd：只放与机器无关的 Compiler / /std:c++20 / /EHsc，以及 CompilationDatabase 指向
    该构建目录；第三方头文件（xtensor / xtl / xsimd / gtest）路径由编译数据库带入，不写死 conan 缓存哈希
  - /std:c++20 用 MSVC 写法是必须的：Compiler: cl 时 driver 是 clang-cl，--std=c++20 会被丢弃并按
    C++14 解析，xtensor 0.27 的 concept 随即报成整片 unknown type name

  验证：
  - 删掉 clangd 用户级配置后，clangd --check 仍输出 Loaded compilation database from
    build/ninja-compile-db/compile_commands.json
  - median.h / freq.h / shape.h / matrix.h / polynomial.h 与 5 个用例文件的 clangd 诊断全清
  - cmake --build --preset release-static --target num_core 通过（该预设不影响 VS 侧构建）
- docs：同步功能表与用例计数，澄清本仓对标 NumPy
  - num.md：中位数 / 形状 / 一维拼接 / 二维转置 / 矩阵求逆 / 多项式拟合求值 / 频率解析日期序列
    共 7 行补上 c++ 符号，功能行计数 44 → 51；用例表 13 个文件 / 120 条 → 18 个文件 / 156 条
  - CONTRIBUTING.md / BUILDING.md / AGENTS.md 的计数同步；BUILDING.md §6.2 增补 ninja-compile-db
    预设的用法与前置条件（MSVC 需在 VS 开发者环境里配置）
  - 语义基准写清楚：本仓对标 NumPy，算法、数值口径与边界行为以它为准；Go 是最早落地的一份实现，
    可作可执行对照，但**不是 spec**（CONTRIBUTING §1 落地现状与 §9.3、AGENTS.md 开工必读表、
    num.md 临时基准）

  验证：
  - ctest --preset release-static → 100% tests passed out of 156
  - 四个文档均为 UTF-8 无 BOM、LF、末尾单个换行
- release version 0.8.6

## [0.8.5] - 2026-11-17
### Changed
- chore[git]: 增加githooks
- docs[multi]：建立 AGENTS / BUILDING / CONTRIBUTING 三份规范
  - CONTRIBUTING 为唯一规范源: 语言角色与演进顺序(python→c++→rust→go→zig→java)、
    目录与多语言布局、命名与数据契约、代码规范(含向量化内核与编码)、文档规范、
    测试、提交、提案、版本与工作准则
  - AGENTS 为 AI 入口: 开工前必读顺序、21 条硬约束(每条带锚点)、主题索引、常用命令、交付前自检
  - BUILDING 记录可执行部分: Go 版本基线、包清单与新增包登记、测试与回归判定、覆盖率与基准、
    汇编内核与架构矩阵、跨架构验证、未落地语言骨架、常见问题
  - 重点约束 temp/: 层级复刻源码结构、禁止平铺、不入库、文档与提交信息不引用其路径,
    且禁止把临时文件写到项目目录之外(家目录 / 系统临时目录 / 外部仓库)
  - 现状: 现阶段仅 Go 已落地, 其余语言列写 —, 不删行不删列
  - 验证: go build ./... 通过、gofmt -l . 无输出、核心包 go vet 干净;
    文档内部锚点 39 处全部有效; 三份文件 UTF-8 无 BOM、LF、末尾换行
- Merge branch '0.8.x' of https://codeberg.org/quant1x/num into 0.8.x
- docs[multi]：建立模块文档骨架并为根包 num 落地功能级文档
  - 新增 docs/MODULE-TEMPLATE.md：标题 + 五节骨架，按本仓口径校准（四门必做、现阶段只判 Go、gofmt ＋ go vet、go.test.sh、仓库未引入重复度工具）
  - 新增 num.md：根包门面 API 62 行功能清单，出向/入向依赖表，§4 用例、覆盖率与基准取实测值，§5 逐条登记缺口
  - 验证：go test . 通过（0.491s）；go test -cover . = 42.1% of statements；gofmt -l . 无输出；go vet . 报 5 处 unreachable code（type.go:211、type.go:296、type_float64.go:134、type_integer.go:75、type_strings.go:188），已登记 §4.4 与 §5
  - 工单：quant1x/num#1
- docs[go]：为 math32 float32 数学函数包补功能级模块文档
  - 新增 math32/math32.md：标题 + 五节，按 docs/MODULE-TEMPLATE.md 骨架填写，与实现同目录
  - 口径：25 个函数为 float32(math.XXX) 薄包装（存在二次舍入），其余为 float32 原生实现；不 panic、不返回 error，定义域外按 IEEE 754 给 NaN/±Inf；amd64/arm64 走手写汇编，其余 7 个 GOARCH 由 stubs_*.s 转 Go 路径
  - 来源与边界：上游 chewxy/math32 引入（BSD 2-Clause），属外部实现，不列入四门推广序列
  - 验证：go test ./math32/ 通过；go test -cover ./math32/ = 81.0% of statements；gofmt -l math32 无输出；go vet ./math32 报 math32/exp.go:34 unreachable code，已登记 §4.4 与 §5
  - 工单：quant1x/num#2
- feat[go]：补齐 arm64 NEON 加速实现
  - 新增 arm64 同名实现，API 与 amd64 一致：accel_neon_arm64.go（1578 行）＋ accel_neon_arm64.s（1695 行，28 个 TEXT 符号）、special_arm64.go、aggregates_arm64.go、matrix_arm64.go、max_arm64.go、min_arm64.go、accel_arm64.go
  - 能力判定统一：accel_amd64.go 抽出 simdSupported()（AVX2＋FMA＋非 darwin）；accel_noasm.go 的构建标签改为 !amd64 && !arm64 并补 simdSupported()；cpu_info.go 增加 ASIMD / SVE，SetAcceleration 改走 simdSupported()
  - arm64 的 UseAVX2 由 cpu.ARM64.HasASIMD 决定，与 amd64 的 AVX2＋FMA 判定对称，不再被误判为不支持
  - 验证：go build ./... 通过；GOOS=linux/windows GOARCH=arm64 交叉编译通过；go test ./internal/functions/ 通过（amd64 直跑）；arm64 测试二进制经 qemu-aarch64-static 执行 PASS；go vet ./internal/functions/ 在 amd64 与 arm64 目标下均无输出；gofmt -l internal/functions 无输出
  - 符号对拍：arm64 覆盖 amd64 全部跨架构导出符号，差异仅 special_amd64.go 私有的 6 个内核（Pow_4x / Pow_8x / Exp_Len8x / Log_Len8x / Log2_Len8x / Log10_Len8x）与 arm64 侧 Zeros_AVX2_F64 / Ones_AVX2_F64
  - 工单：quant1x/num#3
- chore[go]：忽略 temp 目录并为 asm 示例加构建忽略标记
  - .gitignore 补 temp/，与 CONTRIBUTING.md §3.6「temp/ 是垃圾站」对齐，交叉编译产物与一次性脚本不再污染工作树
  - asm/asm2plan9/example.s 补 //go:build ignore：该目录只有 .s 反汇编样例、不属于任何包，加标记后构建与工具链跳过它
  - 验证：go build ./... 通过；go vet ./internal/functions/ 无输出
  - 工单：quant1x/num#3
- docs[go]：为 internal/functions 补功能级模块文档
  - 新增 internal/functions/functions.md：三层分工表（Xxx_Go 参考路径 / Xxx_AVX2 架构内核 / accel_noasm 桩）、统一口径七条、23 行功能清单、出向 7 条与入向 3 条依赖、用例与跨架构验证流程
  - 记录两处既有口径不一致并登记待办：Find_Go 返回 -1 与 §5.6.3「未命中返回 len(x)」不一致；All/Any/None_AVX2 返回 int 而 Go 版返回 bool
  - 验证：go test ./internal/functions/ 通过；go test -cover ./internal/functions/ = 64.5% of statements；gofmt -l internal/functions 与 go vet ./internal/functions/（amd64 与 GOARCH=arm64）均无输出
  - 工单：quant1x/num#4
- docs[go]：为 x32 float32 强类型门面补模块文档
  - 新增 x32/vek.md：标题 + 五节，与 vek.go 同目录同词干
  - 口径：三种 API 形式（Xxx 克隆 / Xxx_Inplace 原地 / Xxx_Into 写 dst 并返回 dst[:len(x)]）、四条 panic 失败约定（等长 / 不重叠 / 容量 / 非空）、比较类对 NaN 返回 false、Find 对外未命中归一为 -1
  - 记录与 x64 的不对称：x32 独有 Sin/Cos/Exp/Log/Log2/Log10 与 SinCos_Into、FromFloat64/ToFloat64，原因是标准库 math 只有 f64
  - 验证：go test ./x32/ 通过；go test -cover ./x32/ = 12.8% of statements（175 个导出函数仅 2 个用例，缺口登记 §5）；gofmt -l x32 与 go vet ./x32/ 无输出
  - 工单：quant1x/num#5
- docs[go]：为 x64 float64 强类型门面补模块文档
  - 新增 x64/vek.md：标题 + 五节，与 vek.go 同目录同词干
  - 口径：三种 API 形式（Xxx 克隆 / Xxx_Inplace 原地 / Xxx_Into 写 dst 并返回 dst[:len(x)]）、四条 panic 失败约定（等长 / 不重叠 / 容量 / 非空）、比较类对 NaN 返回 false、Find 对外未命中归一为 -1
  - 记录与 x32 的不对称：x64 无超越函数（f64 直接用标准库 math），独有 FromFloat32 / ToFloat32
  - 验证：go test ./x64/ 通过；go test -cover ./x64/ = 93.8% of statements；gofmt -l x64 与 go vet ./x64/ 无输出
  - 工单：quant1x/num#6
- docs[multi]：纠正加速开关覆盖的描述错误
  - num.md §4.1 / §5：根包 82 个 Test 未按 accel 两遍跑（只有 align / repeat / diff 的基准用 SetAvx2Enabled 切换），此前措辞把「本包未跑」写得像「适配层未跑」
  - internal/functions/functions.md §4.6 / §5：本包用例直接对拍 Xxx_Go 与 Xxx_AVX2_*，不需要开关；开关由 x32/x64 用例承担，删除误记的「11 个测试文件零引用」待办
  - x32/vek.md、x64/vek.md §4.6 / §5：两份 vek_test.go 顶部都有 accel := []bool{false, functions.Info().Acceleration} 并把用例跑两遍，原文写「未切换 UseAVX2」是错的，改为事实描述并删除对应待办
  - 验证：grep "Info().Acceleration" 命中 x32/vek_test.go:18 与 x64/vek_test.go:27，与本批修改一致
  - 工单：Codeberg 建单限流（30 分钟内 11 单），单号待回填
- test[go]：补齐 x32 强类型门面用例，覆盖率 12.8% → 98.4%
  - 三形式一致性：一元 13 个（含 Sin/Cos/Exp/Log/Log2/Log10）、二元 7 个、标量 6 个，Xxx / Xxx_Inplace / Xxx_Into 结果互相对拍，且 Xxx 不改写入参
  - 语义对拍：比较 6 个及标量变体对朴素谓词、归约 15 个（Sum/Prod/Dot/Norm/Distance/Manhattan*/CosineSimilarity/Mean/Median/Quantile/Min/Max/ArgMin/ArgMax）对朴素实现、累计、布尔 8 个、构造、选择/聚集/散布、转换 12 个、矩阵（MatMul、Mat4Mul 单位阵）
  - 边界与失败：长度 1、2、7、8、9、17、33；特殊值 NaN/±Inf/0；panic 分支（不等长、容量不足、重叠、空切片归约、Quantile q 越界、Mat4Mul 长度非 16）；Find 未命中返回 -1
  - 两条路径：沿用 accel := []bool{false, functions.Info().Acceleration} 跑两遍并在结束时复位开关
  - 基准：新增 BenchmarkUnarySizes / BenchmarkBinarySizes / BenchmarkReduceSizes，量级 10 / 100 / 1_000 / 10_000
  - 发现两处加速内核偏离（Sqrt(+Inf) 返回 NaN；Lt/Lte/Eq/Neq 对 NaN 判错），用例内以注释标注、不把某条架构的临时行为锁成契约，另开缺陷单
  - 验证：go test ./x32/ 通过；go test -cover ./x32/ = 98.4% of statements（原 12.8%）；go test ./x32/ ./x64/ ./internal/functions/ 全绿；arm64 交叉编译后经 qemu-aarch64-static 执行 PASS；gofmt -l x32 与 go vet ./x32/ 无输出
  - 工单：Codeberg 建单限流（30 分钟内 11 单），单号待回填
- docs[go]：登记 x32 补用例发现的三处缺口
  - x32/vek.md §2「比较类」：补注加速路径当前不满足 NaN 语义（Lt/Lte/Eq/Neq 判错），指向 §5
  - x32/vek.md §5：新增三条待办 —— 加速内核 Sqrt(+Inf) 返回 NaN（违反 IEEE 754）、NaN 比较语义错误、ToBool/ToBool_Into 收 []float64 与本包其余 []float32 不一致
  - 依据：补用例时的实测（Go 路径 Sqrt(+Inf)=+Inf 而加速路径为 NaN；Lt(1,NaN) 在加速路径为 true）
  - 工单：Codeberg 建单限流（30 分钟内 11 单），单号待回填
- fix[go]：修正加速内核对 NaN / ±Inf / ±0 的处理
  - amd64 比较内核的标量尾部（Lt / Lte / Eq / Neq 及对应 Number 变体）改用有序比较 + 位掩码，
    NaN 参与比较一律 false、Neq 为 true，与 Xxx_Go 一致
  - amd64 Minimum / MinimumNumber 的标量尾部遇 unordered 不落笔，NaN 保持元素原值
  - amd64 Find 改为有序相等，不再按位判等：NaN 永不命中，+0 命中 -0，未命中返回 len(x)
  - amd64 Sqrt_AVX2_F32 改用 VSQRTPS / VSQRTSS，去掉 rsqrt 近似与 FLT_MIN 掩码：
    Sqrt(+Inf) 恢复 +Inf、NaN 不再变 0、次正规不归零、-0 保留符号
  - arm64 neonMinimum / neonMaximum / neonMinNum / neonMaxNum 改用 FCMGT + BIT，
    不再用 FMIN / FMAX（后者传播 NaN，±0 的取舍也与参考路径不同）
  - 补特殊值用例：TestCompareSpecialValues / TestSqrtSpecialValues / TestFindSpecialValues /
    TestMinimumSpecialValues / TestMaximumSpecialValues，长度覆盖 1 与块边界
  - x32 的 Sqrt(+Inf) 与 NaN 比较断言收紧为严格 IEEE 语义
  - BUILDING.md：记录本仓不含该批内核的 C 源与生成脚本、accel_avx2_amd64.s 按手工维护；
    functions.md / x32/vek.md 同步特殊值与取整口径、用例数与覆盖率实测值

  验证：
  - go build ./... 与 go vet ./internal/functions/ ./x32/ ./x64/ 通过，gofmt 无输出
  - go test ./internal/functions/ ./x32/ ./x64/ . 全绿（覆盖率 functions 67.6%、x32 98.4%）
  - GOARCH=arm64 交叉编译后经 qemu-aarch64-static 执行，internal/functions 用例全绿
  - amd64 go test ./... 仅 asm/asm2plan9 与 asm/c2goasm/cgocmp 失败，属既有实验目录问题；
    arm64 的 x64 TestSpecial 仍红，是既有 Round 半程取偶问题（另行建单）
- fix[go]：arm64 的 Round 改为半程远离零，与 math.Round 一致
  - neonRoundF32 / neonRoundF64 不再用 VFRINTN（半程取偶）：先 FRINTZ 取截断，
    小数绝对值 >= 0.5 时朝远离零的方向补 1，再按掩码位选回写；NaN / ±Inf / ±0 保持原值
  - Go 的 arm64 汇编没有 FRINTA（ties away from zero），只能按比较 + 位选实现；
    新增 0.5 / -0.5 的 f32 / f64 常量
  - 补 TestRoundSpecialValues：0.5 / -0.5 / 1.5 / 2.5 / 0.49999999999999994 /
    2^52-0.5 / MaxFloat64 / 次正规 / ±0 / ±Inf / NaN，与 Round_Go_* 逐位对拍，
    长度覆盖块边界

  验证：
  - go build ./... 与 go vet ./internal/functions/ ./x32/ ./x64/ 通过，gofmt 无输出
  - go test ./internal/functions/ ./x32/ ./x64/ . 全绿（functions 31 个 Test，覆盖率 67.6%）
  - GOARCH=arm64 交叉编译后经 qemu-aarch64-static 执行 internal/functions 全绿，
    含新增的 TestRoundSpecialValues 与本仓既有的 TestRound
  - arm64 的 x64 / x32 用例本轮未复跑（前一轮已确认 x64 的 TestSpecial 因该缺陷失败，
    对应内核现由 functions 层测试逐位覆盖）
- release version 0.8.5

## [0.8.4] - 2026-11-16
### Changed
- refactor[go]：移除对 github.com/quant1x/gox 的依赖
  - logger.Errorf 替换为标准库 log.Printf，exception.New 替换为包内 TypeError
  - 清理随之失效的错误码常量与相关导入
  - go mod tidy 移除 gox 及专属间接依赖 gocsv、goid
  - 验证：go build ./... 通过，主包测试通过；asm 两个包失败为改动前既有问题
- fix[go]: 调整依赖库版本
- release version 0.8.4

## [0.8.3] - 2026-10-10
### Changed
- 更新依赖库版本
- release version 0.8.3

## [0.8.2] - 2026-10-09
### Changed
- 调整go版本到1.27.2
- release version 0.8.2

## [0.8.1] - 2026-06-12
### Changed
- 调整包版本
- update changelog

## [0.8.0] - 2026-06-12
### Changed
- 调整包仓库地址
- update changelog

## [0.7.15] - 2025-10-29
### Changed
- 新增仿rust整型类型命名
- update changelog

## [0.7.14] - 2025-10-29
### Changed
- 更新gox版本到1.25.2
- update changelog

## [0.7.13] - 2025-10-29
### Changed
- 修复滑动窗口的bug
- 修复测试代码
- update changelog

## [0.7.12] - 2025-09-26
### Changed
- 修复测试代码
- update changelog

## [0.7.11] - 2025-09-26
### Changed
- Merge branch 'master' into 0.7.x
  # Conflicts:
  #	CHANGELOG.md
- update changelog

## [0.7.10] - 2025-09-26
### Changed
- !1 feat(rolling): unify rolling implementation and add min_period docs/tests
  * feat(rolling): unify rolling implementation and add min_period docs/tests
  * update changelog
  * 更新依赖库版本
  * update changelog
  * 更新依赖库版本
  * update changelog
  * 更新依赖库版本
  * update changelog
  * 用gox替换x
- 修复测试用例的错误
- update changelog

## [0.7.9] - 2025-09-22
### Changed
- 更新依赖库版本
- update changelog

## [0.7.8] - 2025-09-14
### Changed
- 更新依赖库版本
- update changelog

## [0.7.7] - 2025-09-14
### Changed
- 更新依赖库版本
- update changelog

## [0.7.6] - 2025-09-14
### Changed
- 用gox替换x
- update changelog

## [0.7.5] - 2025-09-14
### Changed
- 删除废弃的测试代码
- update changelog

## [0.7.4] - 2025-09-14
### Changed
- 更新依赖库版本
- update changelog

## [0.7.3] - 2025-09-14
### Changed
- 更新依赖库版本
- update changelog

## [0.7.2] - 2025-09-14
### Changed
- 更新依赖库版本
- update changelog

## [0.7.1] - 2025-09-14
### Changed
- 更新依赖库版本
- update changelog

## [0.7.0] - 2025-09-14
### Changed
- num(go)更换仓库到github
- update changelog

## [0.6.5] - 2025-09-06
### Changed
- 新增频率功能
- update changelog

## [0.6.4] - 2025-09-01
### Changed
- 新增循环展开版本
- update changelog

## [0.6.3] - 2025-09-01
### Changed
- 新增Log1p和Expm1两个函数
- update changelog

## [0.6.2] - 2025-08-30
### Changed
- 新增Linspace函数对标numpy.linspace
- update changelog

## [0.6.1] - 2025-08-30
### Changed
- 修复GoLand提示Cannot infer E
- update changelog

## [0.6.0] - 2025-08-14
### Changed
- 更新依赖库版本, go版本最低1.25
- update changelog
- update changelog

## [0.5.5] - 2025-08-11
### Changed
- 删除废弃的函数
- update changelog

## [0.5.4] - 2025-08-11
### Changed
- 更新依赖库版本
- update changelog

## [0.5.3] - 2025-08-10
### Changed
- 更新依赖库版本
- update changelog

## [0.5.2] - 2025-08-10
### Changed
- 更新依赖库版本
- sort imports
- 新增最小二乘法拟合直线方程式
- update changelog

## [0.5.1] - 2025-08-10
### Changed
- Line新增两条直线相交的方法
- update changelog

## [0.5.0] - 2025-06-25
### Changed
- 更新库版本
- update changelog

## [0.4.6] - 2025-03-10
### Changed
- 更新gox版本到1.22.11
- update changelog

## [0.4.5] - 2025-03-10
### Changed
- 更新gox版本到1.22.10
- update changelog

## [0.4.4] - 2025-03-10
### Changed
- 更新gox版本到1.22.9
- update changelog

## [0.4.3] - 2025-03-10
### Changed
- 补充泛型比较函数注释
- 新增计算波浪极值的函数
- update changelog

## [0.4.2] - 2025-03-10
### Changed
- 更新gox版本到1.22.8
- update changelog

## [0.4.1] - 2025-02-21
### Changed
- 修复34423.125保留2位小数点返回34423.12的错误
- update changelog

## [0.4.0] - 2025-02-15
### Changed
- 更新依赖库gox版本到1.22.0
- update changelog

## [0.3.6] - 2024-08-06
### Changed
- 更新依赖库gox版本到1.21.9
- update changelog

## [0.3.5] - 2024-07-05
### Changed
- 更新依赖库gox版本到1.21.5

## [0.3.4] - 2024-06-20
### Changed
- 更新依赖库gox版本到1.21.4
- update changelog
- update changelog

## [0.3.3] - 2024-06-14
### Changed
- 更新依赖库版本

## [0.3.2] - 2024-05-16
### Changed
- 更新依赖库版本
- update changelog
- update changelog

## [0.3.1] - 2024-05-11
### Changed
- 更新依赖库版本
- update changelog

## [0.3.0] - 2024-05-11
### Changed
- 更新依赖库版本golang.org/x/sys到0.20.0
- update changelog

## [0.2.9] - 2024-04-16
### Changed
- 更新依赖库版本golang.org/x/sys到0.19.0
- update changelog

## [0.2.8] - 2024-04-16
### Changed
- 优化数据集长度对比
- update changelog

## [0.2.7] - 2024-04-16
### Changed
- README新增徽章展示
- 更新依赖库版本
- 修订DataPoint结构的属性描述
- 修订std变量名拼写的错误
- median增加注释
- 新增协方差, 方差函数
- update changelog

## [0.2.6] - 2024-03-28
### Changed
- Line新增两条Line之间夹角的方法
- update changelog

## [0.2.5] - 2024-03-21
### Changed
- 更新依赖库版本
- update changelog

## [0.2.4] - 2024-03-17
### Changed
- 更新依赖库版本
- update changelog

## [0.2.3] - 2024-03-12
### Changed
- 更新go版本
- update changelog

## [0.2.2] - 2024-03-12
### Changed
- 更新gox版本, 删除存留的vek汇编gen代码
- 新增数据点DataPoint结构体
- update changelog

## [0.2.1] - 2024-03-11
### Changed
- 更新gox版本
- update changelog

## [0.2.0] - 2024-03-11
### Changed
- 修复趋势检测的条件错误的bug
- update changelog

## [0.1.9] - 2024-03-11
### Changed
- update changelog

## [0.1.8] - 2024-03-11
### Changed
- 新增cross方法, 返回趋势改变的状态切片
- 优化Line的部分代码, 新增水平和垂直方向距离的计算方法
- 更新gox版本
- 更新其它golang.org/x/依赖库版本
- update changelog
- line新增分析方法cross
- update changelog

## [0.1.7] - 2024-03-09
### Changed
- 增加简易的demo
- 增加makefile文件
- c2goasm不支持avx512
- 调整avx2部分测试代码
- makefile文件屏蔽avx512的代码
- 新增加法计算基准测试代码
- 补充v1版本的基准测试
- 清理废弃的代码
- update changelog

## [0.1.6] - 2024-02-26
### Changed
- 新增周期结构体, 只支持DType类型
- 调整周期结构名
- 优化window的类型匹配
- 优化周期Periods的At函数, 增加返回值是否越界
- 新增构建Point的函数
- 修复Diff基准测试函数引用错误的bug
- 优化滑动窗口机制
- 调整v2版本的Repeat函数
- 简化局部变量名
- update changelog

## [0.1.5] - 2024-02-24
### Changed
- NaN类值使用函数调用, 防止全局变量被篡改
- update changelog

## [0.1.4] - 2024-02-24
### Changed
- 删除废弃的代码
- 新增波浪计算方法
- 优化平行线的计算方法
- update changelog

## [0.1.3] - 2024-02-23
### Changed
- 增加测试代码
- 增加c2goasm第一个demo, 执行完成后有一个异常`atal error: unexpected signal during runtime execution`需要处理
- 新增https://github.com/minio/asm2plan9s.git引入，该项目目前停止维护。
- 新增https://github.com/minio/c2goasm.git引入，该项目目前停止维护。
- 修订REAMDE, 新增2个plan9汇编相关的项目
- IsEmpty函数从builtin迁移至type_strings
- 新增int类型的绝对值函数
- 修订测试数据
- 新增inplace方式的sub函数 x = x - y
- 调整测试数据, 统一泛型类型为E
- shift优化及增加基准测试
- rolling优化及调整测试用例
- 调整DTypeNaN初始化
- 微调sum函数
- num新增NDArray封装, 私有
- 微调sum函数
- 优化非私有的repeat函数
- 修订go.mod
- 优雅和调整Diff函数
- 调整cumsum函数
- 调整内部函数的签名格式__go作为前缀
- update changelog

## [0.1.2] - 2024-02-20
### Changed
- fixed: 增加遗漏的函数
- update changelog

## [0.1.1] - 2024-02-19
### Changed
- 调整浮点输出字符串的精度
- update changelog

## [0.1.0] - 2024-02-18
### Changed
- 细化泛型类型推导的case
- 新增一个go:linkname的测试性代码
- 调整原vek/asm包路径
- 调整vek工具库README源文件名
- 新增abs其它类型的实现函数
- 修正局部变量max告警
- 初步补充README, 增加依赖和参考的工具库
- 调整兼容性私有函数名的前缀, 逐步统一成__go_function
- 补充函数注释
- 优化部分函数
- 新增一组浮点转整型的功能性函数
- 调整函数名
- 新增切片any转int切片
- 优化滑动窗口的分组函数
- 删除废弃的代码
- 修改abs非加速版本的函数名
- 调整部分代码
- 剔除num项目内的SERIES字样
- 优化部分代码
- 删除废弃的代码
- 新增向量repeat函数
- 新增Number参数结构体
- 取消加速开关函数的返回值
- 取消加速开关函数的返回值
- 调整Range函数的代码位置
- 优化Repeat函数, 非avx2加速的类型使用递增2倍速的copy方法
- 优化Align函数
- 删除部分冗余的变量
- 调整窗口源文件名
- update changelog

## [0.0.9] - 2024-02-14
### Changed
- 深度对比函数补充注释
- 类型错误函数增加注释
- 更新gox依赖库版本到1.20.1
- 删除废弃的代码
- 修订错误的测试用例
- update changelog

## [0.0.8] - 2024-02-12
### Changed
- 删除废弃的切片反转函数
- update changelog

## [0.0.7] - 2024-02-12
### Changed
- 调整z-table常量名
- 新增切片克隆反转函数
- 修订参数是sereis的情况, 提取一个接口来转换
- update changelog

## [0.0.6] - 2024-02-12
### Changed
- 优化单元测试
- update changelog

## [0.0.5] - 2024-02-12
### Changed
- 调整string转bool的函数, if改switch
- update changelog

## [0.0.4] - 2024-02-12
### Changed
- 修订错误引用已废弃的gox/num包的问题
- update changelog

## [0.0.3] - 2024-02-12
### Changed
- 调整统一处理类型错误的函数名
- update changelog

## [0.0.2] - 2024-02-12
### Changed
- first commit
- 新增部分计算类功能函数
- 新增测试类功能函数
- 修订math32测试数据
- 删除arm64冗余代码
- 调整代码结构
- 调整package
- update changelog

## [0.0.1] - 2023-12-30
### Changed
- Initial commit
- 初始化go module
- 初始化Changelog


[Unreleased]: https://codeberg.org/quant1x/num/compare/v0.8.10...HEAD
[0.8.10]: https://codeberg.org/quant1x/num/compare/v0.8.9...v0.8.10
[0.8.9]: https://codeberg.org/quant1x/num/compare/v0.8.8...v0.8.9
[0.8.8]: https://codeberg.org/quant1x/num/compare/v0.8.7...v0.8.8
[0.8.7]: https://codeberg.org/quant1x/num/compare/v0.8.6...v0.8.7
[0.8.6]: https://codeberg.org/quant1x/num/compare/v0.8.5...v0.8.6
[0.8.5]: https://codeberg.org/quant1x/num/compare/v0.8.4...v0.8.5
[0.8.4]: https://codeberg.org/quant1x/num/compare/v0.8.3...v0.8.4
[0.8.3]: https://codeberg.org/quant1x/num/compare/v0.8.2...v0.8.3
[0.8.2]: https://codeberg.org/quant1x/num/compare/v0.8.1...v0.8.2
[0.8.1]: https://codeberg.org/quant1x/num/compare/v0.8.0...v0.8.1
[0.8.0]: https://codeberg.org/quant1x/num/compare/v0.7.15...v0.8.0
[0.7.15]: https://codeberg.org/quant1x/num/compare/v0.7.14...v0.7.15
[0.7.14]: https://codeberg.org/quant1x/num/compare/v0.7.13...v0.7.14
[0.7.13]: https://codeberg.org/quant1x/num/compare/v0.7.12...v0.7.13
[0.7.12]: https://codeberg.org/quant1x/num/compare/v0.7.11...v0.7.12
[0.7.11]: https://codeberg.org/quant1x/num/compare/v0.7.10...v0.7.11
[0.7.10]: https://codeberg.org/quant1x/num/compare/v0.7.9...v0.7.10
[0.7.9]: https://codeberg.org/quant1x/num/compare/v0.7.8...v0.7.9
[0.7.8]: https://codeberg.org/quant1x/num/compare/v0.7.7...v0.7.8
[0.7.7]: https://codeberg.org/quant1x/num/compare/v0.7.6...v0.7.7
[0.7.6]: https://codeberg.org/quant1x/num/compare/v0.7.5...v0.7.6
[0.7.5]: https://codeberg.org/quant1x/num/compare/v0.7.4...v0.7.5
[0.7.4]: https://codeberg.org/quant1x/num/compare/v0.7.3...v0.7.4
[0.7.3]: https://codeberg.org/quant1x/num/compare/v0.7.2...v0.7.3
[0.7.2]: https://codeberg.org/quant1x/num/compare/v0.7.1...v0.7.2
[0.7.1]: https://codeberg.org/quant1x/num/compare/v0.7.0...v0.7.1
[0.7.0]: https://codeberg.org/quant1x/num/compare/v0.6.5...v0.7.0
[0.6.5]: https://codeberg.org/quant1x/num/compare/v0.6.4...v0.6.5
[0.6.4]: https://codeberg.org/quant1x/num/compare/v0.6.3...v0.6.4
[0.6.3]: https://codeberg.org/quant1x/num/compare/v0.6.2...v0.6.3
[0.6.2]: https://codeberg.org/quant1x/num/compare/v0.6.1...v0.6.2
[0.6.1]: https://codeberg.org/quant1x/num/compare/v0.6.0...v0.6.1
[0.6.0]: https://codeberg.org/quant1x/num/compare/v0.5.5...v0.6.0
[0.5.5]: https://codeberg.org/quant1x/num/compare/v0.5.4...v0.5.5
[0.5.4]: https://codeberg.org/quant1x/num/compare/v0.5.3...v0.5.4
[0.5.3]: https://codeberg.org/quant1x/num/compare/v0.5.2...v0.5.3
[0.5.2]: https://codeberg.org/quant1x/num/compare/v0.5.1...v0.5.2
[0.5.1]: https://codeberg.org/quant1x/num/compare/v0.5.0...v0.5.1
[0.5.0]: https://codeberg.org/quant1x/num/compare/v0.4.6...v0.5.0
[0.4.6]: https://codeberg.org/quant1x/num/compare/v0.4.5...v0.4.6
[0.4.5]: https://codeberg.org/quant1x/num/compare/v0.4.4...v0.4.5
[0.4.4]: https://codeberg.org/quant1x/num/compare/v0.4.3...v0.4.4
[0.4.3]: https://codeberg.org/quant1x/num/compare/v0.4.2...v0.4.3
[0.4.2]: https://codeberg.org/quant1x/num/compare/v0.4.1...v0.4.2
[0.4.1]: https://codeberg.org/quant1x/num/compare/v0.4.0...v0.4.1
[0.4.0]: https://codeberg.org/quant1x/num/compare/v0.3.6...v0.4.0
[0.3.6]: https://codeberg.org/quant1x/num/compare/v0.3.5...v0.3.6
[0.3.5]: https://codeberg.org/quant1x/num/compare/v0.3.4...v0.3.5
[0.3.4]: https://codeberg.org/quant1x/num/compare/v0.3.3...v0.3.4
[0.3.3]: https://codeberg.org/quant1x/num/compare/v0.3.2...v0.3.3
[0.3.2]: https://codeberg.org/quant1x/num/compare/v0.3.1...v0.3.2
[0.3.1]: https://codeberg.org/quant1x/num/compare/v0.3.0...v0.3.1
[0.3.0]: https://codeberg.org/quant1x/num/compare/v0.2.9...v0.3.0
[0.2.9]: https://codeberg.org/quant1x/num/compare/v0.2.8...v0.2.9
[0.2.8]: https://codeberg.org/quant1x/num/compare/v0.2.7...v0.2.8
[0.2.7]: https://codeberg.org/quant1x/num/compare/v0.2.6...v0.2.7
[0.2.6]: https://codeberg.org/quant1x/num/compare/v0.2.5...v0.2.6
[0.2.5]: https://codeberg.org/quant1x/num/compare/v0.2.4...v0.2.5
[0.2.4]: https://codeberg.org/quant1x/num/compare/v0.2.3...v0.2.4
[0.2.3]: https://codeberg.org/quant1x/num/compare/v0.2.2...v0.2.3
[0.2.2]: https://codeberg.org/quant1x/num/compare/v0.2.1...v0.2.2
[0.2.1]: https://codeberg.org/quant1x/num/compare/v0.2.0...v0.2.1
[0.2.0]: https://codeberg.org/quant1x/num/compare/v0.1.9...v0.2.0
[0.1.9]: https://codeberg.org/quant1x/num/compare/v0.1.8...v0.1.9
[0.1.8]: https://codeberg.org/quant1x/num/compare/v0.1.7...v0.1.8
[0.1.7]: https://codeberg.org/quant1x/num/compare/v0.1.6...v0.1.7
[0.1.6]: https://codeberg.org/quant1x/num/compare/v0.1.5...v0.1.6
[0.1.5]: https://codeberg.org/quant1x/num/compare/v0.1.4...v0.1.5
[0.1.4]: https://codeberg.org/quant1x/num/compare/v0.1.3...v0.1.4
[0.1.3]: https://codeberg.org/quant1x/num/compare/v0.1.2...v0.1.3
[0.1.2]: https://codeberg.org/quant1x/num/compare/v0.1.1...v0.1.2
[0.1.1]: https://codeberg.org/quant1x/num/compare/v0.1.0...v0.1.1
[0.1.0]: https://codeberg.org/quant1x/num/compare/v0.0.9...v0.1.0
[0.0.9]: https://codeberg.org/quant1x/num/compare/v0.0.8...v0.0.9
[0.0.8]: https://codeberg.org/quant1x/num/compare/v0.0.7...v0.0.8
[0.0.7]: https://codeberg.org/quant1x/num/compare/v0.0.6...v0.0.7
[0.0.6]: https://codeberg.org/quant1x/num/compare/v0.0.5...v0.0.6
[0.0.5]: https://codeberg.org/quant1x/num/compare/v0.0.4...v0.0.5
[0.0.4]: https://codeberg.org/quant1x/num/compare/v0.0.3...v0.0.4
[0.0.3]: https://codeberg.org/quant1x/num/compare/v0.0.2...v0.0.3
[0.0.2]: https://codeberg.org/quant1x/num/compare/v0.0.1...v0.0.2

[0.0.1]: https://codeberg.org/quant1x/num/releases/tag/v0.0.1
