# Examples

They show the rules, not a structure to copy: follow the project's structure and formatting.

## Code

Good: one method, read top to bottom.

```csharp
public class OrderService(IOrderRepository repository, IPaymentGateway gateway) {
    public async Task<CheckoutResult> CheckoutAsync(Order order) {
        if (order.Items.Count == 0) return CheckoutResult.Rejected("empty-order");

        var total = order.Items.Sum(item => item.Price * item.Quantity);
        if (total > 100m) total *= 0.9m;

        var payment = await gateway.ChargeAsync(total);
        if (!payment.Approved) return CheckoutResult.Rejected("payment-declined");

        await repository.SaveAsync(order);
        return CheckoutResult.Confirmed(total);
    }
}
```

Bad: private methods with a single caller, a pattern for one `if`, comments that repeat the code.

```csharp
public interface IDiscountStrategy {
    decimal Apply(decimal total);
}

public class TenPercentDiscountStrategy : IDiscountStrategy {
    public decimal Apply(decimal total) => total > 100m ? total * 0.9m : total;
}

public class OrderService(IOrderRepository repository, IPaymentGateway gateway, IDiscountStrategy discount) {
    public async Task<CheckoutResult> CheckoutAsync(Order order) {
        // Validate the order
        if (!IsValid(order)) return CheckoutResult.Rejected("empty-order");

        // Calculate the total
        var total = CalculateTotal(order);
        return await ChargeAndSaveAsync(order, total);
    }

    private static bool IsValid(Order order) => order.Items.Count > 0;

    private decimal CalculateTotal(Order order) => discount.Apply(order.Items.Sum(item => item.Price * item.Quantity));

    private async Task<CheckoutResult> ChargeAndSaveAsync(Order order, decimal total) {
        var payment = await gateway.ChargeAsync(total);
        if (!payment.Approved) return CheckoutResult.Rejected("payment-declined");
        await repository.SaveAsync(order);
        return CheckoutResult.Confirmed(total);
    }
}
```

## Tests

Good: isolated, only the boundaries mocked, literal expected values. The last one is a CsCheck property.

```csharp
public class OrderServiceTests {
    [Fact]
    public async Task CheckoutAsync_TotalAbove100_ChargesWithDiscount() {
        //Arrange
        var repository = Substitute.For<IOrderRepository>();
        var gateway = Substitute.For<IPaymentGateway>();
        gateway.ChargeAsync(108m).Returns(new Payment(true));
        var order = new Order([new Item(60m, 2)]);
        var service = new OrderService(repository, gateway);

        //Act
        var result = await service.CheckoutAsync(order);

        //Assert
        Assert.Equal(CheckoutResult.Confirmed(108m), result);
    }

    [Fact]
    public async Task CheckoutAsync_PaymentDeclined_ReturnsRejected() {
        //Arrange
        var repository = Substitute.For<IOrderRepository>();
        var gateway = Substitute.For<IPaymentGateway>();
        gateway.ChargeAsync(50m).Returns(new Payment(false));
        var order = new Order([new Item(50m, 1)]);
        var service = new OrderService(repository, gateway);

        //Act
        var result = await service.CheckoutAsync(order);

        //Assert
        Assert.Equal(CheckoutResult.Rejected("payment-declined"), result);
    }

    [Fact]
    public async Task CheckoutAsync_AnyPrice_NeverChargesMoreThanThePrice() {
        await Gen.Int[1, 100_000].SampleAsync(async cents => {
            //Arrange
            var price = cents / 100m;
            var repository = Substitute.For<IOrderRepository>();
            var gateway = Substitute.For<IPaymentGateway>();
            gateway.ChargeAsync(Arg.Any<decimal>()).Returns(new Payment(true));
            var order = new Order([new Item(price, 1)]);
            var service = new OrderService(repository, gateway);

            //Act
            var result = await service.CheckoutAsync(order);

            //Assert
            Assert.InRange(result.Total, 0m, price);
        });
    }
}
```

Bad: every test here passes, each with a flaw that the comment names.

```csharp
public class OrderServiceTests {
    private readonly IOrderRepository _repository = Substitute.For<IOrderRepository>();
    private readonly IPaymentGateway _gateway = Substitute.For<IPaymentGateway>();

    // Shared setup: changing it for one test can break the others
    private OrderService CreateService() => new(_repository, _gateway);

    // Implementation-coupled: checks that a call happened, not the result, so a wrong total passes
    [Fact]
    public async Task Checkout_CallsGateway() {
        _gateway.ChargeAsync(Arg.Any<decimal>()).Returns(new Payment(true));
        await CreateService().CheckoutAsync(new Order([new Item(60m, 2)]));
        await _gateway.Received(1).ChargeAsync(Arg.Any<decimal>());
    }

    // Tautological: repeats the calculation, so a misread rule is wrong in both places and still passes
    [Fact]
    public async Task Checkout_ReturnsTotal() {
        _gateway.ChargeAsync(Arg.Any<decimal>()).Returns(new Payment(true));
        var result = await CreateService().CheckoutAsync(new Order([new Item(60m, 2)]));
        Assert.Equal(60m * 2 * 0.9m, result.Total);
    }

    // Mock drift: the real gateway answers Approved = false, never null
    [Fact]
    public async Task Checkout_WhenDeclined_Throws() {
        _gateway.ChargeAsync(Arg.Any<decimal>()).Returns((Payment)null!);
        await Assert.ThrowsAsync<NullReferenceException>(() => CreateService().CheckoutAsync(new Order([new Item(50m, 1)])));
    }
}
```
