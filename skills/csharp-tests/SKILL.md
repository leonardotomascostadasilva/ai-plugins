---
name: csharp-tests
model: sonnet
user-invocable: false
description: C# test conventions with examples. Use with tdd whenever you write or change tests in C#.
---

# C# test conventions

## Rules

- One test class in one file per production class: `OrderService.cs` → `OrderServiceTests.cs` with `OrderServiceTests`. Before creating a test file, look for the existing one and add to it. Never split one class's tests across several test classes or files, such as by method or scenario.
- Every `[Fact]` and `[Theory]` builds its own setup inside the test. No shared setup in the test class constructor, fields, `IClassFixture`, base classes or helper methods such as `CreateSut()` or builders. Repeat the setup instead.
- Every test has exactly the three markers `//Arrange`, `//Act` and `//Assert`, each on its own line, with a blank line between sections. No other comments in tests.
- Prefer primary constructors in production code and test doubles.
- Put the opening brace on the same line as the class, constructor or method signature. Keep a call, its constructor arguments and collection expressions on one line, without breaking arguments across lines.
- Name tests `Method_Scenario_ExpectedResult`.
- Use the test framework, assertion and mocking libraries the repository already uses. With none, use xUnit, its `Assert` and NSubstitute.
- For time, use `TimeProvider` with `FakeTimeProvider` unless the repository already has its own time abstraction.

## Example

```csharp
public class OrderService(IPaymentGateway paymentGateway, TimeProvider timeProvider) {
    public async Task<CheckoutResult> CheckoutAsync(Cart cart) {
        if (cart.Items.Count == 0) return CheckoutResult.Rejected("empty-cart");
        var payment = await paymentGateway.ChargeAsync(cart.Total);
        return CheckoutResult.Confirmed(payment.Id, timeProvider.GetUtcNow());
    }
}

public class OrderServiceTests {
    [Fact]
    public async Task CheckoutAsync_WithValidCart_ReturnsConfirmed() {
        //Arrange
        var paymentGateway = Substitute.For<IPaymentGateway>();
        paymentGateway.ChargeAsync(150m).Returns(PaymentResult.Approved("pay-123"));
        var timeProvider = new FakeTimeProvider(new DateTimeOffset(2026, 12, 14, 10, 0, 0, TimeSpan.Zero));
        var cart = new Cart([new CartItem("SKU-1", 2, 50m), new CartItem("SKU-2", 1, 50m)]);
        var sut = new OrderService(paymentGateway, timeProvider);

        //Act
        var result = await sut.CheckoutAsync(cart);

        //Assert
        Assert.Equal(CheckoutStatus.Confirmed, result.Status);
    }

    [Fact]
    public async Task CheckoutAsync_WithEmptyCart_ReturnsRejected() {
        //Arrange
        var paymentGateway = Substitute.For<IPaymentGateway>();
        var timeProvider = new FakeTimeProvider(new DateTimeOffset(2026, 12, 14, 10, 0, 0, TimeSpan.Zero));
        var cart = new Cart([]);
        var sut = new OrderService(paymentGateway, timeProvider);

        //Act
        var result = await sut.CheckoutAsync(cart);

        //Assert
        Assert.Equal(CheckoutStatus.Rejected, result.Status);
    }
}
```

## Avoid

```csharp
public class OrderServiceTests {
    private readonly IPaymentGateway _paymentGateway = Substitute.For<IPaymentGateway>();

    private OrderService CreateSut() => new(_paymentGateway, TimeProvider.System);

    [Fact]
    public async Task CheckoutAsync_WithEmptyCart_ReturnsRejected()
    {
        // empty cart should be rejected
        var result = await CreateSut().CheckoutAsync(new Cart(
            []));
        Assert.Equal(CheckoutStatus.Rejected, result.Status);
    }
}
```

This shares a field and a helper, misses the section markers, adds a free comment, puts the brace on its own line, breaks a call across lines and uses the real clock.
