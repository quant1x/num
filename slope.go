package num

import (
	"cmp"
	"errors"
	"math"
)

const (
	// 1度=多少弧度
	radiansPreDegrees = math.Pi / 180.00
	// 1弧度=多少度
	degreesPreRadian = 180.00 / math.Pi
)

// Slope 计算斜率
func Slope(x1 int, y1 float64, x2 int, y2 float64) float64 {
	return (y2 - y1) / float64(x2-x1)
}

// TriangleBevel 三角形斜边
func TriangleBevel(slope float64, x1 int, y1 float64, xn int) float64 {
	return slope*float64(xn-x1) + y1
}

// degreesToRadian 角度转弧度
//
//	弧度=角度÷180×π
func degreesToRadian(degrees float64) float64 {
	// degrees * math.Pi / 180
	return degrees * radiansPreDegrees
}

// radianToDegrees 弧度转角度
//
//	角度=弧度×180÷π
func radianToDegrees(radian float64) float64 {
	// (radian * 180) / math.Pi
	return radian * degreesPreRadian
}

// DegreesToSlope 角度转斜率
func DegreesToSlope(x float64) float64 {
	radians := degreesToRadian(x)
	return math.Tan(radians)
}

// SlopeToDegrees 斜率转角度
func SlopeToDegrees(m float64) float64 {
	// math.Atan(m) * 180 / math.Pi
	radians := math.Atan(m)
	degrees := radianToDegrees(radians)
	return degrees
}

// Point 点
type Point struct {
	X float64 // x 轴
	Y float64 // y 轴
}

func NewPoint[T1 Number, T2 Number](x T1, y T2) Point {
	return Point{X: float64(x), Y: float64(y)}
}

func (this Point) Add(p Point) Point {
	return Point{X: this.X + p.X, Y: this.Y + p.Y}
}

func (this Point) ToDataPoint() DataPoint {
	return DataPoint{X: int(this.X), Y: this.Y}
}

// DataPoint 数据点, X轴为时间类切片的索引, Y轴为具体数值
type DataPoint struct {
	X int     // Y切片的索引
	Y float64 // 值
}

func (this DataPoint) ToPoint() Point {
	return Point{X: float64(this.X), Y: this.Y}
}

// Line LineEquation 线性方程式
//
//	① Ax + By + C = 0
//	② 斜率k = -(A/B)
//	③ x截距 = -(C/A), y截距 = -(C/B)
type Line struct {
	slope     float64 // 斜率, k
	intercept float64 // 截距, b
	offset    float64 // 偏移量, 左边点的x周期起始点
}

// CalculateLineEquation 已知两个点, 计算线性方程式
func CalculateLineEquation(point1, point2 Point) Line {
	m := (point2.Y - point1.Y) / (point2.X - point1.X)
	c := point1.Y - m*point1.X

	line := Line{slope: m, intercept: c, offset: point1.X}
	return line
}

// Radian 弧度
func (this Line) Radian() float64 {
	return math.Atan(this.slope)
}

// Degrees 计算角度
func (this Line) Degrees() float64 {
	return this.Radian() * degreesPreRadian
}

// Angle 计算两条直线之间的角度
func (this Line) Angle(other Line) float64 {
	return this.v3Angle(other)
}

func (this Line) v1Angle(other Line) float64 {
	theta := math.Atan(other.slope-this.slope) * degreesPreRadian
	return theta
}

func (this Line) v2Angle(other Line) float64 {
	m := other.slope * this.slope
	if m == -1 {
		if other.slope < 0 {
			return -90
		} else {
			return 90
		}
	}
	theta := math.Atan((other.slope-this.slope)/(1+m)) * degreesPreRadian
	return theta
}

func (this Line) v3Angle(other Line) float64 {
	angle1 := other.Degrees()
	angle2 := this.Degrees()
	theta := angle1 - angle2
	return theta
}

// Equation 返回方程式 A, B, C
func (this Line) Equation() (A, B, C float64) {
	A = this.slope
	B = -1.0
	C = this.intercept
	return
}

// Distance 点到线的距离
//
//	                         ___________
//	公式 |(Ax0 + By0 + C)| / √(A^2 + B^2)
func (this Line) Distance(p Point) float64 {
	A, B, C := this.Equation()
	numerator := A*p.X + B*p.Y + C
	//numerator = math.Abs(numerator)
	denominator := math.Sqrt(A*A + B*B)
	distance := numerator / denominator
	return distance
}

// HorizontalDistance 水平方向距离
//
//	p点到线的水平方向上的距离
func (this Line) HorizontalDistance(p Point) float64 {
	// 计算水平方向相交点, Y轴相等
	x := this.X(p.Y)
	return x - p.X
}

// VerticalDistance 垂直方向距离
//
//	p点到线的垂直方向上的距离
func (this Line) VerticalDistance(p Point) float64 {
	y := this.Y(p.X)
	return y - p.Y
}

// ShortestDistance 计算 与另外一条直线的最短距离
func (this Line) ShortestDistance(other Line) float64 {
	distance := (other.intercept - this.intercept) / math.Sqrt(1+this.slope*this.slope)
	return distance
}

// ParallelLine 通过 一个点的y轴坐标计算一个新的平行线
func (this Line) ParallelLine(p Point) Line {
	newIntercept := p.Y - this.slope*p.X
	return Line{slope: this.slope, intercept: newIntercept, offset: p.X}
}

// X 通过 y 轴坐标计算 x轴坐标
func (this Line) X(y float64) float64 {
	x := (y - this.intercept) / this.slope
	return x
}

// Y 通过 x 轴坐标计算 y轴坐标
func (this Line) Y(x float64) float64 {
	y := this.slope*x + this.intercept
	return y
}

// Incr 增量方式得出line延伸的x轴和y轴
func (this Line) Incr(n int) (x, y float64) {
	xAxis := this.offset + float64(n)
	yAxis := this.Y(xAxis)
	return xAxis, yAxis
}

// SymmetricParallelLine 计算 点对称(等距离)的平行线
func (this Line) SymmetricParallelLine(p Point) Line {
	return this.v2SymmetricParallelLine(p)
}

// SymmetricParallelLine 计算 点对称(等距离)的平行线
func (this Line) v1SymmetricParallelLine(p Point) Line {
	// 1. 确定点p到line的距离
	distance := this.Distance(p)
	// 2. 规划直角三角形
	// 2.1 斜边 Hypotenuse
	hypotenuse := distance
	// 2.2 计算 斜边于底边的角度
	lineDegrees := this.Degrees()
	alpha := 180 - lineDegrees
	radian := degreesToRadian(alpha)
	// 2.3 底边 x, Opposite side
	opposite := hypotenuse * math.Sin(radian)
	// 2.4 邻边 y, Adjacent side
	adjacent := hypotenuse * math.Cos(radian)
	// 3. 计算新的平行线
	newPoint := p.Add(Point{X: opposite, Y: adjacent})
	newLine := this.ParallelLine(newPoint)
	//// 验证2x距离
	//d := this.Distance(newPoint)
	//_ = d
	return newLine
}

// SymmetricParallelLine 计算 点对称(等距离)的平行线
func (this Line) v2SymmetricParallelLine(p Point) Line {
	// 1. 确定点p到line的垂直距离, 即以p的x轴确定line的y坐标
	distance := this.VerticalDistance(p)
	// 2. 确定平行线的点
	newPoint := p.Add(Point{X: 0, Y: -distance})
	// 3. 计算新的平行线
	newLine := this.ParallelLine(newPoint)
	//// 验证2x距离
	//d := this.Distance(newPoint)
	//_ = d
	return newLine
}

// 趋势变化
const (
	TendencyUnchanged       = 0  // 趋势不变
	TendencyBreakThrough    = 1  // break through 突破
	TendencyFallDrastically = -1 // fall drastically 跌破
)

// Extend 延伸线
func (this Line) Extend(data []float64, digits int) (X, Y []float64, tendency int) {
	offset := int(this.offset)
	count := len(data)
	length := count - offset
	x := make([]float64, length)
	y := make([]float64, length)
	for i := 0; i < length; i++ {
		x[i] = float64(i + offset)
		y[i] = this.Y(x[i])
		y[i] = Decimal(y[i], digits)
	}
	X = x
	Y = y
	tendency = TendencyUnchanged
	if length >= 2 {
		d1 := data[count-1]
		d2 := data[count-2]
		y1 := y[length-1]
		y2 := y[length-2]
		if d2 < y2 && d1 > y1 {
			tendency = TendencyBreakThrough
		} else if d2 > y2 && d1 < y1 {
			tendency = TendencyFallDrastically
		}
	}
	return
}

// Analyze 分析线性趋势
func (this Line) Analyze(data []float64, digits int) (X, Y []float64, tendency []LinerTrend) {
	offset := int(this.offset)
	count := len(data)
	length := count - offset
	x := make([]float64, length)
	y := make([]float64, length)
	for i := 0; i < length; i++ {
		x[i] = float64(i + offset)
		y[i] = this.Y(x[i])
		y[i] = Decimal(y[i], digits)
	}
	X = x
	Y = y
	tendency = Cross(data[offset:], y)
	return
}

// Intersect 计算当前直线与另一条直线的交点。
//
//	如果两直线平行（包括重合），则返回 (0, 0) 和 false。
//	否则返回交点坐标和 true。
func (this Line) Intersect(other Line) (Point, bool) {
	m1, b1 := this.slope, this.intercept
	m2, b2 := other.slope, other.intercept

	// 判断是否平行：斜率相等
	if m1 == m2 {
		return Point{}, false // 无唯一交点
	}

	// 解方程：x = (b2 - b1) / (m1 - m2)
	x := (b2 - b1) / (m1 - m2)
	// 代入第一条直线求 y
	y := m1*x + b1

	return Point{X: x, Y: y}, true
}

// FitLine 使用最小二乘法对给定的数据点 (x, y) 进行线性回归拟合，得到一条直线
//
// 返回值：
//
//	Line: 拟合的直线（slope: 斜率, intercept: 截距, offset: 第一个x值）
//	bool: 是否成功拟合（false 表示数据无效或无法确定唯一直线，如垂直线趋势）
//
// 数学模型：y = slope * x + intercept
//
// 条件：
//   - len(x) == len(y) 且 ≥ 2
//   - x 的值不能全部相同（否则斜率无定义，退化为垂直线，无法用斜截式表示）
func FitLine(x, y []float64) (Line, bool) {
	n := len(x)

	// 检查长度一致性
	if n == 0 || len(y) != n {
		return Line{}, false
	}

	// 至少需要两个点才能定义一条直线
	if n < 2 {
		// 单点情况：无法确定斜率，返回水平线（可选策略），但标记为不成功
		return Line{slope: 0, intercept: y[0], offset: x[0]}, false
	}

	// 累加项
	var sumX, sumY, sumXY, sumXX float64
	for i := 0; i < n; i++ {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumXX += x[i] * x[i]
	}

	nf := float64(n)
	denom := nf*sumXX - sumX*sumX // 分母：nΣx² - (Σx)²

	// 判断是否所有 x 几乎相同（趋近于垂直线）
	const epsilon = 1e-10
	if math.Abs(denom) < epsilon {
		return Line{}, false // 无法确定斜率（垂直线趋势），返回失败
	}

	// 计算斜率 k 和截距 b
	slope := (nf*sumXY - sumX*sumY) / denom
	intercept := (sumY - slope*sumX) / nf

	// offset 设为第一个 x 值，便于后续 Extend / Incr 使用
	offset := x[0]

	line := Line{
		slope:     slope,
		intercept: intercept,
		offset:    offset,
	}

	return line, true
}

// 趋势变化
const (
	Unchanged       = 0  // 趋势不变
	BreakThrough    = 1  // break through 突破
	FallDrastically = -1 // fall drastically 跌破
)

// LinerTrend 线性趋势
type LinerTrend struct {
	X     int // 索引
	State int // 状态
}

// Cross 上穿和下穿
//
//	a 上穿或者下穿b的状态集合
func Cross[E Number](a, b []E) []LinerTrend {
	length := len(a)
	list := make([]LinerTrend, length)
	count := 0
	for i := 1; i < length; i++ {
		front := i - 1
		current := i
		if a[front] < b[front] && a[current] > b[current] {
			// a 上穿 b
			list[count] = LinerTrend{X: current, State: BreakThrough}
			count++
		} else if a[front] > b[front] && a[current] < b[current] {
			// a 下穿 b
			list[count] = LinerTrend{X: current, State: FallDrastically}
			count++
		}
	}
	list = list[:count]
	return list
}

// QuantizationFactor 量化因子接口
type QuantizationFactor interface {
	// Normalize 归一化, 标准化, 数据预处理
	Normalize()
}

func PeeksAndValleys[E Number](x []E) (peeks, valleys []int) {
	return
}

// 波浪 wave 波峰波谷
type wave struct {
	data        []float64 // 原始数据
	diff        []int     // 一阶差分
	peakIndex   []int     // 波峰位置存储
	valleyIndex []int     // 波谷位置存储
	peakCount   int       // 所识别的波峰计数
	valleyCount int       // 所识别的波谷计数
}

// InitPV 创建并初始化波峰波谷
func initWave(data []float64) *wave {
	n := len(data)
	if n == 0 {
		return nil
	}
	pv := wave{
		data:        data,
		diff:        make([]int, n),
		peakIndex:   make([]int, n),
		valleyIndex: make([]int, n),
	}
	for i := 0; i < n; i++ {
		pv.diff[i] = 0
		pv.peakIndex[i] = -1
		pv.valleyIndex[i] = -1
	}
	pv.peakCount = 0
	pv.valleyCount = 0
	return &pv
}

// Normalize 归一化, 预处理
// 前向差分
func (this *wave) Normalize() {
	n := len(this.data)
	//step 1: 首先进行前向差分，并归一化
	for i := 0; i < n-1; i++ {
		c := this.data[i]
		b := this.data[i+1]
		if b-c > 0 {
			this.diff[i] = 1
		} else if b-c < 0 {
			this.diff[i] = -1
		} else {
			this.diff[i] = 0
		}
		this.diff[i] = cmp.Compare(b, c)
	}
}

// Find 找波峰波谷
func (this *wave) Find() {
	n := len(this.data)
	//step 1: 首先进行前向差分，并归一化
	for i := 0; i < n-1; i++ {
		c := this.data[i]
		b := this.data[i+1]
		sampleDiff := b - c
		if sampleDiff > 0 {
			this.diff[i] = 1
		} else if sampleDiff < 0 {
			this.diff[i] = -1
		} else {
			this.diff[i] = 0
		}
	}

	// step 2: 对相邻相等的点进行领边坡度处理
	for i := 0; i < n-1; i++ {
		if this.diff[i] == 0 {
			if i == (n - 2) {
				if this.diff[i-1] >= 0 {
					this.diff[i] = 1
				} else {
					this.diff[i] = -1
				}
			} else {
				if this.diff[i+1] >= 0 {
					this.diff[i] = 1
				} else {
					this.diff[i] = -1
				}
			}
		}
	}
	// step 3: 对相邻相等的点进行领边坡度处理
	for i := 0; i < n-1; i++ {
		sampleDiff := this.diff[i+1] - this.diff[i]
		if sampleDiff == -2 {
			// 波峰识别
			this.peakIndex[this.peakCount] = i + 1
			this.peakCount++
		} else if sampleDiff == 2 {
			// 波谷识别
			this.valleyIndex[this.valleyCount] = i + 1
			this.valleyCount++
		}
	}
}

// adjustIndex 处理索引越界，根据mode返回有效索引
func adjustIndex(i, length int, mode string) int {
	if length == 0 {
		return 0
	}
	if i < 0 {
		switch mode {
		case "clip":
			return 0
		case "wrap":
			return (i%length + length) % length
		default:
			return 0 // 默认为clip模式
		}
	} else if i >= length {
		switch mode {
		case "clip":
			return length - 1
		case "wrap":
			return i % length
		default:
			return length - 1 // 默认为clip模式
		}
	}
	return i
}

// ArgRelExtrema 检测数据中的相对极值点
func ArgRelExtrema(data []float64, comparator func(a, b float64) bool, order int, mode string) ([]bool, error) {
	if order < 1 {
		return nil, errors.New("order必须为大于等于1的整数")
	}

	dataLen := len(data)
	results := make([]bool, dataLen)
	for i := range results {
		results[i] = true
	}

	for shift := 1; shift <= order; shift++ {
		anyTrue := false
		for i := 0; i < dataLen; i++ {
			// 计算左右偏移后的索引
			plusIndex := adjustIndex(i+shift, dataLen, mode)
			minusIndex := adjustIndex(i-shift, dataLen, mode)

			// 比较当前值与左右值
			current := data[i]
			plusVal := data[plusIndex]
			minusVal := data[minusIndex]

			// 应用比较函数
			cmpPlus := comparator(current, plusVal)
			cmpMinus := comparator(current, minusVal)

			// 更新结果数组
			results[i] = results[i] && cmpPlus && cmpMinus

			if results[i] {
				anyTrue = true
			}
		}

		// 如果所有结果都为false，提前终止
		if !anyTrue {
			break
		}
	}

	return results, nil
}
