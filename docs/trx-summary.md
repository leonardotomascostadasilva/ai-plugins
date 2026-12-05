# TRX summaries

Run dotnet test with --logger trx and a distinct results directory per test project. Then use engineering trx PATH.trx for each file. It returns observed UnitTestResult counts and up to 12 failed test names/messages, bounded in size; unknown or skipped outcomes remain non-passing. Missing, oversized or empty reports fail. Keep raw TRX locally and inspect only targeted errors. This does not replace the test process exit status or prove all expected tests ran. A summary is not an acceptance gate on its own. No stack traces are copied into model context by default.
