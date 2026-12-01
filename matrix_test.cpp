#include <cmath>
#include <cstddef>
#include <gtest/gtest.h>
#include <vector>

#include <num/builtin.h>
#include <num/matrix.h>
#include <num/type.h>

// spec: matrix.go
//
// 覆盖口径：concat1d 拼成 n×3（长度不够抛 LengthMismatch）；transpose2d 行列互换；
// inverse 走 Gauss-Jordan，非方阵抛 LengthMismatch；matmul 维度不匹配抛
// LengthMismatch。求逆不做主元搜索，奇异矩阵得到 Inf/NaN 而不报错（与 Go 一致）。




namespace {

    using num::f64;
    using num::Matrix;
    using num::Vector;

    TEST(Concat1D, BuildsNBy3) {
        const Vector<f64> a = {1.0, 2.0, 3.0};
        const Vector<f64> b = {4.0, 5.0, 6.0};
        const Vector<f64> c = {7.0, 8.0, 9.0};
        const Matrix<f64> m = num::concat1d(a, b, c);
        ASSERT_EQ(m.shape(0), 3u);
        ASSERT_EQ(m.shape(1), 3u);
        EXPECT_DOUBLE_EQ(m(0, 0), 1.0);
        EXPECT_DOUBLE_EQ(m(0, 1), 4.0);
        EXPECT_DOUBLE_EQ(m(0, 2), 7.0);
        EXPECT_DOUBLE_EQ(m(2, 0), 3.0);
        EXPECT_DOUBLE_EQ(m(2, 2), 9.0);
    }

    TEST(Concat1D, ShortInputThrows) {
        const Vector<f64> a = {1.0, 2.0, 3.0};
        const Vector<f64> b = {4.0, 5.0};
        const Vector<f64> c = {7.0, 8.0, 9.0};
        EXPECT_THROW(num::concat1d(a, b, c), num::LengthMismatch);
        EXPECT_THROW(num::concat1d(a, c, b), num::LengthMismatch);
    }

    TEST(Transpose2D, SwapsRowsAndColumns) {
        Matrix<f64> m = Matrix<f64>::from_shape({2, 3});
        m(0, 0) = 1.0;
        m(0, 1) = 2.0;
        m(0, 2) = 3.0;
        m(1, 0) = 4.0;
        m(1, 1) = 5.0;
        m(1, 2) = 6.0;
        const Matrix<f64> t = num::transpose2d(m);
        ASSERT_EQ(t.shape(0), 3u);
        ASSERT_EQ(t.shape(1), 2u);
        EXPECT_DOUBLE_EQ(t(0, 0), 1.0);
        EXPECT_DOUBLE_EQ(t(1, 0), 2.0);
        EXPECT_DOUBLE_EQ(t(2, 1), 6.0);
    }

    TEST(Inverse, TwoByTwo) {
        Matrix<f64> m = Matrix<f64>::from_shape({2, 2});
        m(0, 0) = 4.0;
        m(0, 1) = 7.0;
        m(1, 0) = 2.0;
        m(1, 1) = 6.0;
        const Matrix<f64> inv = num::inverse(m);
        EXPECT_NEAR(inv(0, 0), 0.6, 1e-12);
        EXPECT_NEAR(inv(0, 1), -0.7, 1e-12);
        EXPECT_NEAR(inv(1, 0), -0.2, 1e-12);
        EXPECT_NEAR(inv(1, 1), 0.4, 1e-12);
    }

    TEST(Inverse, IdentityStaysIdentity) {
        Matrix<f64> m = Matrix<f64>::from_shape({3, 3});
        // from_shape 不清零（见 type.h），非对角位置必须显式写 0
        m.fill(0.0);
        for (std::size_t i = 0; i < 3; ++i) {
            m(i, i) = 1.0;
        }
        const Matrix<f64> inv = num::inverse(m);
        for (std::size_t i = 0; i < 3; ++i) {
            for (std::size_t j = 0; j < 3; ++j) {
                EXPECT_NEAR(inv(i, j), i == j ? 1.0 : 0.0, 1e-12);
            }
        }
    }

    // 逆矩阵回乘应得到单位阵（顺序累加，容差按矩阵规模放宽）
    TEST(Inverse, MultiplyBackGivesIdentity) {
        Matrix<f64> m = Matrix<f64>::from_shape({3, 3});
        m(0, 0) = 2.0;  m(0, 1) = -1.0; m(0, 2) = 0.0;
        m(1, 0) = -1.0; m(1, 1) = 2.0;  m(1, 2) = -1.0;
        m(2, 0) = 0.0;  m(2, 1) = -1.0; m(2, 2) = 2.0;
        const Matrix<f64> product = num::matmul(num::inverse(m), m);
        for (std::size_t i = 0; i < 3; ++i) {
            for (std::size_t j = 0; j < 3; ++j) {
                EXPECT_NEAR(product(i, j), i == j ? 1.0 : 0.0, 1e-9);
            }
        }
    }

    TEST(Inverse, NonSquareThrows) {
        const Matrix<f64> m = Matrix<f64>::from_shape({2, 3});
        EXPECT_THROW(num::inverse(m), num::LengthMismatch);
    }

    TEST(Inverse, SingularYieldsNonFinite) {
        // 无主元搜索：奇异矩阵不报错，结果里出现 Inf / NaN
        Matrix<f64> m = Matrix<f64>::from_shape({2, 2});
        m(0, 0) = 1.0;
        m(0, 1) = 2.0;
        m(1, 0) = 2.0;
        m(1, 1) = 4.0;
        const Matrix<f64> inv = num::inverse(m);
        bool any_non_finite = false;
        for (std::size_t i = 0; i < 2; ++i) {
            for (std::size_t j = 0; j < 2; ++j) {
                if (!std::isfinite(inv(i, j))) {
                    any_non_finite = true;
                }
            }
        }
        EXPECT_TRUE(any_non_finite);
    }

    TEST(Matmul, DimensionMismatchThrows) {
        const Matrix<f64> a = Matrix<f64>::from_shape({2, 3});
        const Matrix<f64> b = Matrix<f64>::from_shape({2, 3});
        EXPECT_THROW(num::matmul(a, b), num::LengthMismatch);
    }

    TEST(Matmul, BasicProduct) {
        Matrix<f64> a = Matrix<f64>::from_shape({2, 2});
        a(0, 0) = 1.0;
        a(0, 1) = 2.0;
        a(1, 0) = 3.0;
        a(1, 1) = 4.0;
        Matrix<f64> b = Matrix<f64>::from_shape({2, 2});
        b(0, 0) = 5.0;
        b(0, 1) = 6.0;
        b(1, 0) = 7.0;
        b(1, 1) = 8.0;
        const Matrix<f64> d = num::matmul(a, b);
        EXPECT_DOUBLE_EQ(d(0, 0), 19.0);
        EXPECT_DOUBLE_EQ(d(0, 1), 22.0);
        EXPECT_DOUBLE_EQ(d(1, 0), 43.0);
        EXPECT_DOUBLE_EQ(d(1, 1), 50.0);
    }

}  // namespace

//
// 覆盖口径：顺序累加、累加器类型即元素类型（f32 入参按 f32 累加）；长度不等抛
// LengthMismatch；空输入为 0。二维族按 Go 的口径验证：Dot2D 的行数取左矩阵列数、
// Dot2D_V1 各取右下 3×3、Dot2D1 要求左矩阵列数等于向量长度。




namespace {

    using num::f32;
    using num::f64;
    using num::Matrix;
    using num::Vector;

    TEST(Dot1D, Basic) {
        EXPECT_DOUBLE_EQ(num::dot1d(Vector<f64>{1.0, 2.0, 3.0}, Vector<f64>{4.0, 5.0, 6.0}), 32.0);
        EXPECT_DOUBLE_EQ(num::dot1d(Vector<num::i32>{1, 2, 3}, Vector<num::i32>{4, 5, 6}), 32);
        EXPECT_DOUBLE_EQ(num::dot1d(Vector<f64>{-1.0, 2.0}, Vector<f64>{3.0, -4.0}), -11.0);
    }

    TEST(Dot1D, EmptyIsZero) {
        EXPECT_DOUBLE_EQ(num::dot1d(Vector<f64>::from_shape({0}), Vector<f64>::from_shape({0})), 0.0);
    }

    TEST(Dot1D, Float32AccumulatesInFloat32) {
        const Vector<f32> a = {0.1f, 0.2f};
        const Vector<f32> b = {0.3f, 0.4f};
        const f32 expected = 0.1f * 0.3f + 0.2f * 0.4f;
        EXPECT_FLOAT_EQ(num::dot1d(a, b), expected);
    }

    TEST(Dot1D, LengthMismatchThrows) {
        EXPECT_THROW(num::dot1d(Vector<f64>{1.0, 2.0}, Vector<f64>{1.0}), num::LengthMismatch);
        EXPECT_THROW(num::dot1d(Vector<f64>{1.0}, Vector<f64>{1.0, 2.0}), num::LengthMismatch);
    }

    Matrix<f64> make_matrix(std::size_t rows, std::size_t cols, const std::vector<f64> &values) {
        Matrix<f64> m = Matrix<f64>::from_shape({rows, cols});
        for (std::size_t i = 0; i < rows; ++i) {
            for (std::size_t j = 0; j < cols; ++j) {
                m(i, j) = values[i * cols + j];
            }
        }
        return m;
    }

    TEST(Dot2D, SquareProduct) {
        const Matrix<f64> a = make_matrix(2, 2, {1.0, 2.0, 3.0, 4.0});
        const Matrix<f64> b = make_matrix(2, 2, {5.0, 6.0, 7.0, 8.0});
        const Matrix<f64> d = num::dot2d(a, b);
        ASSERT_EQ(d.shape(0), 2u);
        ASSERT_EQ(d.shape(1), 2u);
        EXPECT_DOUBLE_EQ(d(0, 0), 19.0);
        EXPECT_DOUBLE_EQ(d(0, 1), 22.0);
        EXPECT_DOUBLE_EQ(d(1, 0), 43.0);
        EXPECT_DOUBLE_EQ(d(1, 1), 50.0);
    }

    // Go 的 Dot2D 行数取 a 的列数：3×2 的 a 只会用前 2 行
    TEST(Dot2D, RowCountComesFromLeftColumns) {
        const Matrix<f64> a = make_matrix(3, 2, {1.0, 2.0, 3.0, 4.0, 5.0, 6.0});
        const Matrix<f64> b = make_matrix(2, 3, {1.0, 0.0, 2.0, 0.0, 1.0, 3.0});
        const Matrix<f64> d = num::dot2d(a, b);
        ASSERT_EQ(d.shape(0), 2u);
        ASSERT_EQ(d.shape(1), 3u);
        EXPECT_DOUBLE_EQ(d(0, 0), 1.0);
        EXPECT_DOUBLE_EQ(d(0, 1), 2.0);
        EXPECT_DOUBLE_EQ(d(0, 2), 8.0);
        EXPECT_DOUBLE_EQ(d(1, 0), 3.0);
        EXPECT_DOUBLE_EQ(d(1, 1), 4.0);
        EXPECT_DOUBLE_EQ(d(1, 2), 18.0);
    }

    TEST(Dot2D, TooFewRowsThrows) {
        // a.cols = 3 但 b 只有 2 行
        const Matrix<f64> a = make_matrix(2, 3, {1.0, 2.0, 3.0, 4.0, 5.0, 6.0});
        const Matrix<f64> b = make_matrix(2, 2, {1.0, 0.0, 0.0, 1.0});
        EXPECT_THROW(num::dot2d(a, b), num::LengthMismatch);
    }

    // Go 的 Dot2D_V1：各取右下 3×3 再相乘，右边乘单位阵应还原该 3×3 块
    TEST(Dot2D_V1, UsesBottomRightBlock) {
        std::vector<f64> va;
        for (std::size_t i = 0; i < 4; ++i) {
            for (std::size_t j = 0; j < 4; ++j) {
                va.push_back(static_cast<f64>(i * 4 + j));
            }
        }
        const Matrix<f64> a = make_matrix(4, 4, va);
        const Matrix<f64> eye = make_matrix(4, 4, {1.0, 0.0, 0.0, 0.0,
                                                   0.0, 1.0, 0.0, 0.0,
                                                   0.0, 0.0, 1.0, 0.0,
                                                   0.0, 0.0, 0.0, 1.0});
        const Matrix<f64> d = num::dot2d_v1(a, eye);
        ASSERT_EQ(d.shape(0), 3u);
        ASSERT_EQ(d.shape(1), 3u);
        EXPECT_DOUBLE_EQ(d(0, 0), 5.0);
        EXPECT_DOUBLE_EQ(d(0, 2), 7.0);
        EXPECT_DOUBLE_EQ(d(1, 0), 9.0);
        EXPECT_DOUBLE_EQ(d(2, 2), 15.0);
    }

    TEST(Dot2D_V1, SmallMatrixThrows) {
        const Matrix<f64> a = make_matrix(2, 2, {1.0, 2.0, 3.0, 4.0});
        EXPECT_THROW(num::dot2d_v1(a, a), num::LengthMismatch);
    }

    TEST(Dot2D1, MatrixTimesVector) {
        const Matrix<f64> a = make_matrix(2, 3, {1.0, 2.0, 3.0, 4.0, 5.0, 6.0});
        const Vector<f64> b = {1.0, 1.0, 1.0};
        const Vector<f64> d = num::dot2d1(a, b);
        ASSERT_EQ(d.size(), 2u);
        EXPECT_DOUBLE_EQ(d[0], 6.0);
        EXPECT_DOUBLE_EQ(d[1], 15.0);
    }

    TEST(Dot2D1, LengthMismatchThrows) {
        const Matrix<f64> a = make_matrix(2, 3, {1.0, 2.0, 3.0, 4.0, 5.0, 6.0});
        EXPECT_THROW(num::dot2d1(a, Vector<f64>{1.0, 1.0}), num::LengthMismatch);
    }

}  // namespace
