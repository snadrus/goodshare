# goodshare
Share a high-contention thingy in Go the best way. 

PLEASE add a test:

func TestMyUpdater(t *testing.T) {
  foo := NewFoo()
  b := testgoodshare.ValidateUpdater(foo.sharedBaz, func(i T) o T{
    return foo.bazChangerFunc(i, stuffWeUpdateTo1, stuffWeUpdateTo2)
  })
  if !b {
    t.Fail("Bad updater memory management.")
  }
}