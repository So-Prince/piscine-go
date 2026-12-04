package piscine

import "testing"

func TestAbortReturnsMedian(t *testing.T) {
	tests := []struct {
		name   string
		values [5]int
		want   int
	}{
		{name: "unordered positive values", values: [5]int{5, 1, 4, 2, 3}, want: 3},
		{name: "negative values", values: [5]int{-8, -1, -5, -3, -2}, want: -3},
		{name: "repeated values", values: [5]int{7, 7, 2, 7, 9}, want: 7},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Abort(test.values[0], test.values[1], test.values[2], test.values[3], test.values[4])
			if got != test.want {
				t.Fatalf("Abort() = %d, want %d", got, test.want)
			}
		})
	}
}

func TestBasicAtoi(t *testing.T) {
	if got := BasicAtoi("2048"); got != 2048 {
		t.Fatalf("BasicAtoi() = %d, want 2048", got)
	}
	if got := BasicAtoi("0"); got != 0 {
		t.Fatalf("BasicAtoi() = %d, want 0", got)
	}
}

func TestBTreeInsertDataMaintainsOrderingAndParents(t *testing.T) {
	root := BTreeInsertData(nil, "m")
	BTreeInsertData(root, "c")
	BTreeInsertData(root, "t")
	BTreeInsertData(root, "a")
	BTreeInsertData(root, "f")

	if root.Left == nil || root.Left.Data != "c" {
		t.Fatal("expected c to be the root's left child")
	}
	if root.Right == nil || root.Right.Data != "t" {
		t.Fatal("expected t to be the root's right child")
	}
	if root.Left.Left == nil || root.Left.Left.Data != "a" {
		t.Fatal("expected a to be the left child of c")
	}
	if root.Left.Right == nil || root.Left.Right.Data != "f" {
		t.Fatal("expected f to be the right child of c")
	}
	if root.Left.Parent != root || root.Right.Parent != root ||
		root.Left.Left.Parent != root.Left || root.Left.Right.Parent != root.Left {
		t.Fatal("expected parent pointers to reference the correct parent nodes")
	}
}
