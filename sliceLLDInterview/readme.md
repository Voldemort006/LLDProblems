Design and implement a backend service for an order management system that handles the complete lifecycle of orders from creation to fulfillment, including returns.
The system should maintain proper state transitions, handle events effectively, and maintain a comprehensive audit trail of all operations.
Core Requirements
1. Order Management
   •Create orders with:
   oCustomer information
   oLine items (products, quantities, prices)
   oShipping address
   oPayment information
   oSpecial instructions
   •Update order details before processing
   •Track order status through its lifecycle
   •Handle order cancellations
   •Process order returns and refunds

2. Order State Management

   oDRAFT
   oPLACED
   oCONFIRMED
   oPROCESSING
   oSHIPPED
   oDELIVERED
   oRETURNED
   oCANCELLED

•Handle state transitions with proper validation
•Maintain state history
•Support order fulfillment workflow

3. Event Handling
   •Generate events for state transitions
   •Handle async notifications
   •Process fulfillment events
   •Manage return events
   •Support webhook notifications

Technical Requirements

State Machine Implementation
•Define valid state transitions
•Implement transition guards
•Handle concurrent state changes
•Maintain transition history

Event Processing
•Implement event publishing
•Handle event subscriptions
•Ensure event ordering
•Support event replay - this is not done for now

Database Design
•Implement transactional operations
•Handle data consistency
•Support audit logging
•Maintain event log

Error Handling
•Implement retry mechanism
•Handle failed transitions
•Process partial failures

ENUM()

Database Design
- orders
    - id
    - userId
    - status
    - created_at
    - updated_at
    - created_by
    - updaeted_by
    - instructions - json
    - ... metadata
    - payment_collected(1|0)

- orderLineItems
    - id
    - orderId(FK)
    - description
    - totalAmount
    - quantity
      created/updated/..metadata

- orderUnits
- id
- orderLineitemId(FK)
- amount
- variantId
- tax
- discount
  ..created_at/updated_at/...metadata

Refunds(user_intent)
- id
- userId
- orderId
  created_at

RefundsUnits(all the units that he want to return)
- id
- refundId
- variantId
- refund_amount
- refund_tax


Order_reservation
- inventory - blocked
- promos - blocked

singleton
- orderManagement - Facade
- Single responsiblity principle
- modular code
- Validator class () - validateOrderPlacement - assertInventory
- StateManagementClass




•
Support rollback operations


create order
confirm order
place refund

check audit logs of order status transition