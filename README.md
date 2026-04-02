# Go Constant Time Compare

## Why?

I am wondering why should use `subtle.ConstantTimeCompare` instead of string comparison directly.
In security purpose, fast response is too risky because attacker can guess what is passphrase from response time.
Using hash before compare because `if len(x) != len(y)` can expose length of key so hash key and input first, then compare.
It is safer. e.g. `5 != 4 -> response 100ms` and `5 != 5 then for loop -> response 1s`. Now attackers know passphrase length is 5,
but when hash before compare length of key always same `sha256 = 64 hex string`.
