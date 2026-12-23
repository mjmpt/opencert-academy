---
id: pcpp1-l-012
exam: python-pcpp1
exam_version: PCPP1-32-101 Exam Syllabus, aligned with PCPP-32-101
objective_ids:
- python-pcpp1-1.6
lang: en
title: Apply ABC inheritance and virtual subclass rules
summary: Distinguish inherited abstract contracts from virtual registration and understand what each relationship
  guarantees.
origin: ai-draft
sources:
- url: https://docs.python.org/3/library/abc.html
  title: abc, Abstract Base Classes (Python documentation)
  checked: '2026-12-23'
  expect:
  - these and their descendants will be considered subclasses of the registering ABC by the built-in issubclass()
    function
  - the registering ABC won’t show up in their MRO
- url: https://peps.python.org/pep-3119/
  title: PEP 3119, Introducing Abstract Base Classes
  checked: '2026-12-23'
  expect:
  - The last two asserts are equivalent to the following two
  - This implementation can be called via the super mechanism
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

## A registered type passes type checks but lacks a behavior

A data platform accepts storage backends maintained by internal teams and by an older vendor package. The internal backends can inherit a shared implementation, but the vendor class cannot be edited or made to inherit from the platform’s base class. The platform team must decide whether to require a real inheritance contract or only recognize the external type for classification.

## Virtual registration and actual method resolution

### Regular inheritance carries behavior

When a class subclasses an ABC, Python includes that base in the class’s method resolution order (MRO). The subclass inherits concrete methods and can call them through ordinary lookup. It also inherits abstract requirements. Until the subclass implements every remaining abstract method and property, the class cannot be instantiated.

An abstract method is allowed to contain an implementation. A subclass override can call `super()` to reuse that code. This is useful when the parent implementation validates common arguments, prepares a shared value, or performs a stable part of a cooperative method chain. The override must still satisfy the abstract requirement by defining the member itself. Calling the abstract parent implementation does not make the subclass abstract again.

The ABC’s shared implementation is appropriate only when its assumptions are part of the contract. For example, a base `close` method might flush a common buffer if all subclasses follow the same buffer convention. It should not inspect private attributes that only one backend happens to have. Contract methods should describe stable behavior, not an incidental implementation detail.

### Virtual subclasses classify without inheriting

`ABCMeta.register(SomeClass)` registers an unrelated class as a virtual subclass. `issubclass(SomeClass, TheABC)` and `isinstance(instance, TheABC)` then return true. However, the ABC does not appear in the registered class’s MRO. Its concrete methods are not inherited, and its abstract methods do not force the registered class to implement anything.

That distinction is easy to miss. Registration changes recognition by `isinstance` and `issubclass`; it does not retrofit behavior or verify that the class actually follows the interface. Register only when the external type already conforms to the semantic contract and callers need the classification. If code needs to call a method supplied by the ABC, registration is insufficient. Use an adapter or a real subclass that delegates to the external object.

### Abstract method requirements and descriptors

Abstract properties, class methods, and static methods can express requirements beyond ordinary instance methods. Put `@abstractmethod` inside the descriptor decorator sequence. For example, on an abstract class method, `@classmethod` is above `@abstractmethod`. On an abstract property, `@property` is above `@abstractmethod`. This ordering lets the descriptor expose its abstract status to the ABC machinery.

A class may inherit abstract methods from multiple bases. Inspect the declarations and implement the inherited names deliberately. Multiple inheritance can produce a metaclass conflict if unrelated bases use incompatible metaclasses. In most ordinary application code, inherit from `ABC` and avoid introducing a custom metaclass unless there is a specific framework requirement. If a custom metaclass is needed, it may need to derive from `ABCMeta` so abstract tracking remains active.

| Relationship | `issubclass` result | Shared ABC methods available through lookup | Abstract requirements enforced |
|---|---|---|---|
| Normal subclass | True | Yes, subject to normal MRO | Yes |
| Registered virtual subclass | True | No | No |
| Class with matching method names only | Usually False | No | No |
| Adapter that subclasses ABC | True | Yes, plus delegated behavior | Yes for adapter methods |

### ABC checks are not complete behavioral tests

ABCs combine nominal inheritance with recognition hooks. A `__subclasshook__` can customize subclass checks, and registration can establish virtual membership. Neither mechanism proves that an object behaves correctly for every input. Method presence is weaker than a behavioral guarantee. If a storage API promises that `read` returns bytes and `write` is durable after success, the implementation must be tested against those semantics.

For plugin systems, treat discovery and validation as separate steps. Discovery finds an entry point or configured class. ABC construction checks that ordinary subclasses fulfilled abstract names. A startup validation test checks expected behavior with a controlled fixture. A health check may check environment-dependent services. Keeping those steps separate makes failures easier to explain and avoids treating a true `issubclass` result as proof of operational readiness.

## Check registration and concrete support separately

The platform can use a real ABC for maintained implementations, then wrap an older vendor class. The example runs on Python 3 and illustrates why registration alone would not supply the `describe` method.

```python
from abc import ABC, abstractmethod


class Store(ABC):
    @abstractmethod
    def read(self, key: str) -> bytes:
        """Return the stored bytes for a key."""

    def describe(self) -> str:
        return f"store={type(self).__name__}"


class MemoryStore(Store):
    def __init__(self) -> None:
        self._data: dict[str, bytes] = {}

    def read(self, key: str) -> bytes:
        return self._data[key]

    def write(self, key: str, value: bytes) -> None:
        self._data[key] = value


class VendorDisk:
    def load(self, name: str) -> bytes:
        return name.encode("utf-8")


class DiskAdapter(Store):
    def __init__(self, backend: VendorDisk) -> None:
        self._backend = backend

    def read(self, key: str) -> bytes:
        return self._backend.load(key)


store = DiskAdapter(VendorDisk())
print(isinstance(store, Store))
print(store.describe())
print(store.read("daily-report"))
```

`MemoryStore` and `DiskAdapter` are ordinary subclasses. They inherit `describe`, and Python checks that they implement `read` before permitting instances. `VendorDisk` has a `load` method with different naming and no inheritance relationship. The adapter converts the platform’s `read` call into the vendor’s `load` call and inherits the shared description method.

Now consider registering the vendor class:

```python
Store.register(VendorDisk)

vendor = VendorDisk()
print(isinstance(vendor, Store))
print("Store" in [base.__name__ for base in VendorDisk.__mro__])
```

The instance check is true after registration, but `describe` remains unavailable on `vendor`, and `read` is absent. Registration is only a classification promise. In this example it would be misleading to register `VendorDisk` as a `Store`, because its method name and contract differ. The adapter is safer because it translates between interfaces and can validate return types or normalize errors.

Suppose another external class already implements the exact required behavior and cannot be changed. Registering may be acceptable if the platform uses the ABC only to select a compatible dispatch branch and does not rely on inherited helpers. Document the semantic promise near the registration. Add tests that exercise the class through the same operations that the dispatch branch will use. If the ABC adds a new requirement later, remember that registration will not make the old class implement it.

The team should avoid using an ABC as a runtime schema validator for arbitrary objects. `isinstance` answers a relationship question according to the ABC machinery. It does not inspect every value, contact a backend, or guarantee that methods will succeed. At startup, instantiate maintained subclasses, run a small contract test using temporary storage, and separately check production credentials and mounts. For third-party implementations, keep an adapter boundary with explicit error conversion and input validation.

## Show that virtual registration does not supply an implementation

The [Python ABCMeta reference](https://docs.python.org/3/library/abc.html#abc.ABCMeta) describes `register()` and explains that a registered type is absent from the ABC's actual inheritance path. The adapted test separates the type relationship from a method supplied by the ABC.

```python
from abc import ABC

class ReportSource(ABC):
    def source_kind(self):
        return "report"

class Adapter:
    def read(self):
        return ("R14",)

ReportSource.register(Adapter)
candidate = Adapter()
assert isinstance(candidate, ReportSource)
assert ReportSource not in Adapter.__mro__
assert not hasattr(candidate, "source_kind")
assert candidate.read() == ("R14",)
print(isinstance(candidate, ReportSource))
```

The type check succeeds because the registration identifies a virtual subclass. It does not place ReportSource in Adapter's MRO, so its method is not acquired. A plugin interface that needs both an abstract classification and a source-kind method must check the actual behavior. The registered fixture here demonstrates how those decisions differ without relying on third-party plugin code.

## Avoid assuming registration injects methods

- **Expecting registered classes to inherit helper methods.** Registration changes recognition only. Use inheritance or a delegating adapter when code needs behavior.
- **Assuming virtual registration enforces abstract members.** The registered class is not made abstract. Test its contract explicitly.
- **Treating a true `isinstance` result as proof of correctness.** It does not verify return values, durability, or availability.
- **Putting `@abstractmethod` outside `@property` or `@classmethod`.** The abstract marker should be the innermost decorator.
- **Adding a custom metaclass without considering `ABCMeta`.** The abstract tracking can be lost or produce a conflict. Derive compatibly when necessary.

## Distinguish actual and virtual subclasses for the exam

- Compare ordinary subclassing with virtual subclass registration.
- Recall that virtual registration affects `isinstance` and `issubclass` but does not add the ABC to the MRO.
- Determine when an adapter is needed to translate an external API into an ABC contract.
- Recognize that abstract methods can include reusable implementations called through `super()`.
- Separate type recognition from behavioral testing and operational health checks.

## Verify behavior after any ABC registration

- Ordinary inheritance provides method lookup and abstract requirement enforcement.
- `register` makes an unrelated class count as a virtual subclass for ABC checks.
- A virtual subclass does not inherit helper methods and is not checked for abstract members.
- Adapters bridge incompatible APIs while preserving the application’s required contract.
- ABC membership helps classify objects but cannot prove behavior or service health.
- Test semantic guarantees directly at the plugin boundary.
