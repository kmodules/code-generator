/*
Copyright AppsCode Inc. and Contributors

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package util

import (
	"k8s.io/gengo/v2/types"
)

// HasObjectMeta returns true if t embeds metav1.ObjectMeta. Mirrors the
// member-name check genStatus (in generator_for_type.go) already uses to
// detect a Status field, rather than resolving the member's type -- an
// embedded field's Go name is its type's unqualified name, so an embedded
// metav1.ObjectMeta always appears as a member literally named "ObjectMeta"
// regardless of which package path is used to reach it.
func HasObjectMeta(t *types.Type) bool {
	for _, m := range t.Members {
		if m.Name == "ObjectMeta" {
			return true
		}
	}
	return false
}

// createOnlyVerbs is every verb client-gen can generate a method for, minus
// "create" itself -- used by IsCreateOnly to check that none of them are
// active.
var createOnlyVerbs = func() []string {
	out := make([]string, 0, len(SupportedVerbs)-1)
	for _, v := range SupportedVerbs {
		if v != "create" {
			out = append(out, v)
		}
	}
	return out
}()

// IsCreateOnly returns true if tags' effective verb set is exactly
// {create} -- i.e. the type was declared with
// "+genclient:onlyVerbs=create" (or an equivalent skipVerbs combination
// that leaves only create active). Get/List/Update/Delete/Watch/Patch/Apply
// all need to address a specific already-created instance -- Get/Update/
// Delete/Watch by name, List by label/field selectors on a collection that
// itself requires namespace/identity to be meaningful, Apply by identity
// for server-side merge -- so a type exposing any of them needs a real
// identity (metav1.ObjectMeta) regardless of whether create is also
// present. Only pure create-only types (no other verb) can use the
// lightweight kmodules.xyz/client-go/gentype client, which has no way to
// address an existing object at all.
func IsCreateOnly(tags Tags) bool {
	for _, verb := range createOnlyVerbs {
		if tags.HasVerb(verb) {
			return false
		}
	}
	return tags.HasVerb("create")
}
