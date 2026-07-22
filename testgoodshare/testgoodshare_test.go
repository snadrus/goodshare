package testgoodshare

import "testing"

func TestValidateUpdater(t *testing.T) {
	type Bag struct {
		Items []int
		Meta  map[string]int
		Ref   *int
	}

	t.Run("pure value update", func(t *testing.T) {
		ok := ValidateUpdater(1, func(old int) int { return old + 1 })
		if !ok {
			t.Fatal("expected valid updater")
		}
	})

	t.Run("new slice allocation", func(t *testing.T) {
		ok := ValidateUpdater(Bag{Items: []int{1, 2}}, func(old Bag) Bag {
			items := append([]int(nil), old.Items...)
			items[0] = 99
			return Bag{Items: items}
		})
		if !ok {
			t.Fatal("expected valid updater")
		}
	})

	t.Run("mutate shared slice", func(t *testing.T) {
		ok := ValidateUpdater(Bag{Items: []int{1, 2}}, func(old Bag) Bag {
			old.Items[0] = 99
			return old
		})
		if ok {
			t.Fatal("expected invalid updater")
		}
	})

	t.Run("share slice without mutation", func(t *testing.T) {
		ok := ValidateUpdater(Bag{Items: []int{1, 2}}, func(old Bag) Bag {
			return old
		})
		if !ok {
			t.Fatal("expected valid updater when shared memory is unchanged")
		}
	})

	t.Run("mutate shared map", func(t *testing.T) {
		ok := ValidateUpdater(Bag{Meta: map[string]int{"a": 1}}, func(old Bag) Bag {
			old.Meta["a"] = 2
			return old
		})
		if ok {
			t.Fatal("expected invalid updater")
		}
	})

	t.Run("mutate shared pointer", func(t *testing.T) {
		n := 5
		ok := ValidateUpdater(Bag{Ref: &n}, func(old Bag) Bag {
			*old.Ref = 6
			return old
		})
		if ok {
			t.Fatal("expected invalid updater")
		}
	})

	t.Run("new pointer allocation", func(t *testing.T) {
		n := 5
		ok := ValidateUpdater(Bag{Ref: &n}, func(old Bag) Bag {
			v := *old.Ref + 1
			return Bag{Ref: &v}
		})
		if !ok {
			t.Fatal("expected valid updater")
		}
	})
}
