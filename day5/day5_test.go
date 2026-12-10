package main

import "testing"

func TestOps_Append(t *testing.T) {
	op := Append{Value: 5}
	result := op.Apply(0)
	expected := 5
	if result != expected {
		t.Errorf("Expected Append(5, 0) = %v, got %v", expected, result)
	}

	result = op.Apply(3)
	expected = 35
	if result != expected {
		t.Errorf("Expected Append(5, 3) = %v, got %v", expected, result)
	}

	op = Append{Value: 0}
	result = op.Apply(3)
	expected = 30
	if result != expected {
		t.Errorf("Expected Append(0, 3) = %v, got %v", expected, result)
	}
}

func TestOps_Divide(t *testing.T) {
	op := Divide{Value: 7}
	result := op.Apply(118)
	expected := 16
	if result != expected {
		t.Errorf("Expected Divide(7, 118) = %v, got %v", expected, result)
	}
}

func TestOps_Replace(t *testing.T) {
	op := Replace{From: 1, To: 8}
	result := op.Apply(101)
	expected := 808
	if result != expected {
		t.Errorf("Expected Replace(1, 101) = %v, got %v", expected, result)
	}

	op = Replace{From: 0, To: 9}
	result = op.Apply(101)
	expected = 191
	if result != expected {
		t.Errorf("Expected Replace(0, 101) = %v, got %v", expected, result)
	}

	result = op.Apply(0)
	expected = 9
	if result != expected {
		t.Errorf("Expected Replace(0, 0) = %v, got %v", expected, result)
	}
}

func TestOps_Oct(t *testing.T) {
	op := Oct{}
	result := op.Apply(123)
	expected := 173
	if result != expected {
		t.Errorf("Expected Oct(123) = %v, got %v", expected, result)
	}

	result = op.Apply(173)
	expected = 255
	if result != expected {
		t.Errorf("Expected Oct(173) = %v, got %v", expected, result)
	}
}

func TestOps_Bksp(t *testing.T) {
	op := Bksp{}
	result := op.Apply(123)
	expected := 12
	if result != expected {
		t.Errorf("Expected Bksp(123) = %v, got %v", expected, result)
	}

	result = op.Apply(12)
	expected = 1
	if result != expected {
		t.Errorf("Expected Bksp(12) = %v, got %v", expected, result)
	}

	result = op.Apply(1)
	expected = 0
	if result != expected {
		t.Errorf("Expected Bksp(1) = %v, got %v", expected, result)
	}
}

func TestPart1_Example(t *testing.T) {
	content := `[9] [*9] [/2] [1->9] [oct] [bksp]`
	expected := 4268
	result := part1(content)
	if result != expected {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestPart2_Example(t *testing.T) {
	content := `[9] [*9] [/2] [1->9] [oct] [bksp]`
	expected := 35332647
	result := part2(content)
	if result != expected {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}
