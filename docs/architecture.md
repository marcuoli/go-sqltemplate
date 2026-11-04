# Architecture

The root package owns the public library API. Tests are co-located and examples use external test packages to exercise the public surface as consumers do. There are no dependencies on application internals, database clients, environment inventories or product-specific configuration.

Preserve public contracts and typed error identity across module releases. Implementation details remain unexported. Keep formatting or filesystem policy documented at its API boundary; callers own application workflow, business rules, localization and final presentation choices.

Build and validation scripts are development tooling. They select external output/cache/scratch locations and do not run from the library at runtime. Source provenance and publication evidence are retained privately outside the module.
