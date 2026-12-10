# Property Comparisons

In a manner similar to (but simpler than) property conversions, we are also generating property comparisons, allowing the operator to identify the differences between the desired and actual states of resource properties. These are a building block for #2811.

Primitive difference messages use type-specific formatting: `%s` for strings and errors, `%d` for integers (including `uint32` and `uint64`), `%g` for floats, and `%t` for booleans. Internal-only primitives (`ARMIDType` and `AnyType`) are not supported; unsupported primitives cause a generation-time panic.
