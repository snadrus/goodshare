package goodshare

import (
	"testing"

	"golang.org/x/sync/errgroup"
)

func TestGoodShare(t *testing.T) {
	g := Create(1)
	g.Set(func(old int) int {
		return old + 1
	})
	if g.Get() != 2 {
		t.Errorf("Expected 2, got %d", g.Get())
	}
}

func TestGoodShareConcurrent(t *testing.T) {
	g := Create(1)
	eg := errgroup.Group{}
	for i := 0; i < 10; i++ {
		eg.Go(func() error {
			g.Set(func(old int) int {
				return old + i
			})
			return nil
		})
	}
	_ = eg.Wait()
	if g.Get() != 1+0+1+2+3+4+5+6+7+8+9 {
		t.Errorf("Expected 11, got %d", g.Get())
	}
}

func TestStruct(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	g := Create(Person{Name: "John", Age: 30})
	g.Set(func(old Person) Person {
		return Person{Name: old.Name + " Doe", Age: old.Age + 1}
	})
	if g.Get().Name != "John Doe" {
		t.Errorf("Expected John Doe, got %s", g.Get().Name)
	}
	if g.Get().Age != 31 {
		t.Errorf("Expected 31, got %d", g.Get().Age)
	}
}
