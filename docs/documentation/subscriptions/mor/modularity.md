# MOR Modularity Notes

When designing the modular architecture for a MOR, consider the following:

- A MOR uses one provider, such as Paddle or Polar, but not both at the same time.
- Providers handle pricing differently: Paddle lets you create separate prices, while Polar does not. An adapter alone may not be enough.

## Plan and price ownership

Which component should provide plans, and why?

- `/plans` returns plans, but it does not include prices. Calling a provider from this endpoint would create a dependency in the wrong direction.
- Each provider should retrieve its own plans, then join them with data from that source.
- Before enabling a provider, synchronize its data with the local collection.
- Decide how to select one provider or the other.
- For example, Paddle supports Google Pay configuration in its dashboard.
- Subscriptions can be queried from Paddle. There are generally few records, so periodic checks should be sufficient.

Before enabling both providers, associate the products and validate the Paddle plan-to-plan relationship. A product may be created at runtime without this relationship, leaving it nil.
