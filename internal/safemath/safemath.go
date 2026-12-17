package safemath

import "math"

// WouldOverflow проверяет переполнение при сложении двух чисел
// Нельзя передавать отрицательные числа
func WouldOverflow(a, b int) bool {
	return a > math.MaxInt-b
}
