// Copyright 2017 The Bazel Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package starlark_test

import (
	"fmt"
	"testing"

	"github.com/superlinear-space/starlark-go/starlark"
	"github.com/superlinear-space/starlark-go/syntax"
)

// TestDecorators exercises the decorator extension end-to-end: registration
// side-effects, name rebinding to the decorator result, and stacked decorators
// applied innermost-first.
func TestDecorators(t *testing.T) {
	const src = `
registered = []

def test(fn):
    registered.append(fn)
    return fn

def twice(fn):
    def wrapper():
        return fn() + fn()
    return wrapper

@test
def test_alpha():
    return "a"

# stacked: test_beta = test(twice(test_beta))
@test
@twice
def test_beta():
    return "b"

results = [f() for f in registered]
beta_result = test_beta()
`
	opts := &syntax.FileOptions{Decorators: true}
	thread := &starlark.Thread{Name: "deco"}
	globals, err := starlark.ExecFileOptions(opts, thread, "deco.star", src, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(globals["results"]); got != `["a", "bb"]` {
		t.Errorf("results = %s, want [\"a\", \"bb\"]", got)
	}
	if got := fmt.Sprint(globals["beta_result"]); got != `"bb"` {
		t.Errorf("beta_result = %s, want \"bb\"", got)
	}
}

// TestDecoratorsDisabled confirms '@' is a parse error unless opted in.
func TestDecoratorsDisabled(t *testing.T) {
	const src = "@test\ndef f():\n    pass\n"
	thread := &starlark.Thread{Name: "deco"}
	if _, err := starlark.ExecFileOptions(&syntax.FileOptions{}, thread, "deco.star", src, nil); err == nil {
		t.Fatal("expected parse error when decorators disabled, got nil")
	}
}
