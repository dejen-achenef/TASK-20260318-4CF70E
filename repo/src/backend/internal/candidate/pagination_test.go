package candidate

import "testing"

func TestNormalizePagination(t *testing.T) {
	page, pageSize, totalPages := normalizePagination(0, 1000, 25)
	if page != 1 {
		t.Fatalf("expected default page=1, got %d", page)
	}
	if pageSize != 100 {
		t.Fatalf("expected page_size clamped to 100, got %d", pageSize)
	}
	if totalPages != 1 {
		t.Fatalf("expected total_pages=1, got %d", totalPages)
	}
}

func TestNormalizePaginationEmptyPage(t *testing.T) {
	page, pageSize, totalPages := normalizePagination(3, 8, 0)
	if page != 3 || pageSize != 8 {
		t.Fatalf("unexpected pagination values: page=%d pageSize=%d", page, pageSize)
	}
	if totalPages != 0 {
		t.Fatalf("expected total_pages=0 for empty result set, got %d", totalPages)
	}
}
