# Independent extraction worker

## Why
The synchronous intake is verified, but no independent consumer currently produces its pending-review document. Add a bounded, lease-fenced worker which reuses the real document extractor and original metadata contract.

## Changes
Define worker coordination and failure semantics first. Persisted task/outbox adapters, broker transport and an independent command must be integrated and verified before enabling an asynchronous upload route. Existing synchronous behavior remains available.

## Impact
New repository contract and service orchestration. No automatic publication, new public service, migration execution or cleanup. Database/broker acceptance remains required.
