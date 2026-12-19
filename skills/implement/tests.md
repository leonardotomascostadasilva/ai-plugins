# Good and Bad Tests

## Good Tests

**Integration-style**: Test through real interfaces, not mocks of internal parts.

```csharp
// GOOD: Tests observable behavior
[Fact]
public async Task CheckoutAsync_WithValidCart_ReturnsConfirmed() {
    //Arrange
    var paymentGateway = Substitute.For<IPaymentGateway>();
    paymentGateway.ChargeAsync(50m).Returns(PaymentResult.Approved("pay-123"));
    var timeProvider = new FakeTimeProvider(new DateTimeOffset(2026, 12, 14, 10, 0, 0, TimeSpan.Zero));
    var cart = new Cart([new CartItem("SKU-1", 1, 50m)]);
    var sut = new OrderService(paymentGateway, timeProvider);

    //Act
    var result = await sut.CheckoutAsync(cart);

    //Assert
    Assert.Equal(CheckoutStatus.Confirmed, result.Status);
}
```

Characteristics:

- Tests behavior users/callers care about
- Uses public API only
- Survives internal refactors
- Describes WHAT, not HOW
- One logical assertion per test

## Bad Tests

**Implementation-detail tests**: Coupled to internal structure.

```csharp
// BAD: Tests implementation details
[Fact]
public async Task CheckoutAsync_WithCart_CallsPaymentServiceProcess() {
    //Arrange
    var paymentService = Substitute.For<IPaymentService>();
    var sut = new Checkout(paymentService);

    //Act
    await sut.CheckoutAsync(cart, payment);

    //Assert
    await paymentService.Received(1).ProcessAsync(cart.Total);
}
```

Red flags:

- Mocking internal collaborators
- Testing private methods
- Asserting on call counts/order
- Test breaks when refactoring without behavior change
- Test name describes HOW not WHAT
- Verifying through external means instead of interface

```csharp
// BAD: Bypasses interface to verify
[Fact]
public async Task CreateUserAsync_WithName_SavesToDatabase() {
    //Arrange
    var sut = new UserService(db);

    //Act
    await sut.CreateUserAsync(new NewUser("Alice"));

    //Assert
    var row = await db.QuerySingleOrDefaultAsync<UserRow>("SELECT * FROM users WHERE name = @name", new { name = "Alice" });
    Assert.NotNull(row);
}

// GOOD: Verifies through interface
[Fact]
public async Task CreateUserAsync_WithName_MakesUserRetrievable() {
    //Arrange
    var sut = new UserService(db);

    //Act
    var user = await sut.CreateUserAsync(new NewUser("Alice"));

    //Assert
    var retrieved = await sut.GetUserAsync(user.Id);
    Assert.Equal("Alice", retrieved.Name);
}
```

**Tautological tests**: Expected value restates the implementation, so the test passes by construction.

```csharp
// BAD: Expected value is recomputed the way the code computes it
[Fact]
public void CalculateTotal_WithLineItems_ReturnsSum() {
    //Arrange
    LineItem[] items = [new LineItem(10m), new LineItem(5m)];
    var expected = items.Sum(i => i.Price);

    //Act
    var total = PriceCalculator.CalculateTotal(items);

    //Assert
    Assert.Equal(expected, total);
}

// GOOD: Expected value is an independent, known literal
[Fact]
public void CalculateTotal_WithLineItems_ReturnsSum() {
    //Arrange
    LineItem[] items = [new LineItem(10m), new LineItem(5m)];

    //Act
    var total = PriceCalculator.CalculateTotal(items);

    //Assert
    Assert.Equal(15m, total);
}
```
