package utils

import "testing"

type TestCase struct {
	Name  string
	Input string
	Result int64
}

func Test(t *testing.T, testCases []TestCase, solver Solver) {
	for _, testCase := range testCases {
		name := testCase.Name
		if name == "" {
			name = testCase.Input
		}
		t.Run(name, func(t *testing.T) {
			if result := solver(testCase.Input); result != testCase.Result {
				t.Errorf("%s: expected %d, got %d", testCase.Name, testCase.Result, result)
			}
		})
	}
}
