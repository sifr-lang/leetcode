package main

import (
	"slices"
	"testing"
)

func TestExample1(t *testing.T) {
	nums1 := []string{"01", "10"}
	ans1 := findDifferentBinaryString(nums1)
	checkEqual(t, len(ans1), len(nums1))
}

func TestExample2(t *testing.T) {
	nums1 := []string{"01", "10"}
	ans1 := findDifferentBinaryString(nums1)
	if slices.Contains(nums1, ans1) {
		t.Fatalf("got %q, already present in %q", ans1, nums1)
	}
}

func TestExample3(t *testing.T) {
	nums2 := []string{"00", "01"}
	ans2 := findDifferentBinaryString(nums2)
	checkEqual(t, len(ans2), len(nums2))
}

func TestExample4(t *testing.T) {
	nums2 := []string{"00", "01"}
	ans2 := findDifferentBinaryString(nums2)
	if slices.Contains(nums2, ans2) {
		t.Fatalf("got %q, already present in %q", ans2, nums2)
	}
}

func TestExample5(t *testing.T) {
	nums3 := []string{"111", "011", "001"}
	ans3 := findDifferentBinaryString(nums3)
	checkEqual(t, len(ans3), len(nums3))
}

func TestExample6(t *testing.T) {
	nums3 := []string{"111", "011", "001"}
	ans3 := findDifferentBinaryString(nums3)
	if slices.Contains(nums3, ans3) {
		t.Fatalf("got %q, already present in %q", ans3, nums3)
	}
}
