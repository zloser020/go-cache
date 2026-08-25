package context

import (
	"context"
	"testing"
	"time"
)

type mykey struct {
}

func TestContext(t *testing.T) {
	// 一般是链路起点
	ctx := context.Background()
	// 在不确定context该怎么用的时候用TODO()
	// ctx := context.TODO()

	ctx = context.WithValue(ctx, mykey{}, "my-value")
	ctx, cancel := context.WithCancel(ctx)
	// 用完ctx再调用cancel()
	defer cancel()

	// 用ctx
	val, ok := ctx.Value(mykey{}).(string)
	if !ok {
		t.Error("value is not a string")
	}
	t.Log(val)
}

func TestWithCancel(t *testing.T) {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)

	go func() {
		time.Sleep(1 * time.Second)
		cancel()
	}()
	<-ctx.Done()
	t.Log("hello cancel:", ctx.Err())
}

func TestWithDeadline(t *testing.T) {
	ctx := context.Background()
	ctx, cancel := context.WithDeadline(ctx, time.Now().Add(3*time.Second))
	deadline, _ := ctx.Deadline()
	t.Log("deadline:", deadline)
	defer cancel()
	<-ctx.Done()
	t.Log("hello deadline:", ctx.Err())
}

func TestWithTimeout(t *testing.T) {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	deadline, _ := ctx.Deadline()
	t.Log("deadline:", deadline)
	defer cancel()
	<-ctx.Done()
	t.Log("hello cancel:", ctx.Err())
}

func TestContext_Parent(t *testing.T) {
	ctx := context.Background()
	parent := context.WithValue(ctx, mykey{}, "my-value")
	child := context.WithValue(parent, mykey{}, "my-new-value")
	t.Log("parent my-key:", parent.Value(mykey{}))
	t.Log("child my-key:", child.Value(mykey{}))

	parent1 := context.WithValue(ctx, "map", map[string]string{})
	child1, cancel := context.WithTimeout(parent1, time.Second)
	defer cancel()
	val, ok := child1.Value("map").(map[string]string)
	if !ok {
		t.Error("value is not a string")
	}
	val["name"] = "george"
	newVal, ok := parent1.Value("map").(map[string]string)
	if !ok {
		t.Error("value is not a string")
	}
	t.Log("newVal:", newVal["name"])
}
