# Good and Bad Tests

## Good Tests

**Integration-style**: Test through real interfaces, not mocks of internal parts.

```csharp
// GOOD: Tests observable behavior
[Fact]
public async Task CheckoutAsync_ValidCart_IsConfirmed() {
    //Arrange
    var cart = new Cart();
    cart.Add(new Product("book", 10m));
    var checkout = new Checkout(new FakePaymentGateway());

    //Act
    var result = await checkout.CheckoutAsync(cart);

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
public async Task CheckoutAsync_ValidCart_CallsProcessOnPaymentService() {
    //Arrange
    var cart = new Cart();
    var paymentService = Substitute.For<IPaymentService>();
    var checkout = new Checkout(paymentService);

    //Act
    await checkout.CheckoutAsync(cart);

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
public async Task CreateUserAsync_NewName_SavesRow() {
    //Arrange
    var users = new UserService(db);

    //Act
    await users.CreateUserAsync("Alice");

    //Assert
    var row = await db.QuerySingleOrDefaultAsync<UserRow>("SELECT * FROM users WHERE name = @name", new { name = "Alice" });
    Assert.NotNull(row);
}

// GOOD: Verifies through interface
[Fact]
public async Task CreateUserAsync_NewName_UserIsRetrievable() {
    //Arrange
    var users = new UserService(db);

    //Act
    var user = await users.CreateUserAsync("Alice");

    //Assert
    var retrieved = await users.GetUserAsync(user.Id);
    Assert.Equal("Alice", retrieved.Name);
}
```

**Tautological tests**: Expected value restates the implementation, so the test passes by construction.

```csharp
// BAD: Expected value is recomputed the way the code computes it
[Fact]
public void CalculateTotal_TwoItems_SumsPrices() {
    //Arrange
    LineItem[] items = [new(10m), new(5m)];
    var expected = items.Sum(item => item.Price);

    //Act
    var total = Order.CalculateTotal(items);

    //Assert
    Assert.Equal(expected, total);
}

// GOOD: Expected value is an independent, known literal
[Fact]
public void CalculateTotal_TwoItems_SumsPrices() {
    //Arrange
    LineItem[] items = [new(10m), new(5m)];

    //Act
    var total = Order.CalculateTotal(items);

    //Assert
    Assert.Equal(15m, total);
}
```
