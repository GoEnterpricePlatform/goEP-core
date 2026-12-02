# Plan Service Notes

- Decide how to expose CRUD routes for plans. Items could use a nested route such as `/plans/{id}/items`.
- Decide what happens to a plan's items when the plan is deleted: remove them automatically, or ask the user to confirm deletion of the plan and all its items.
- Apply the same decision to updates.
- Decide how deleting items should remove their variation relationships, including from the UI.
- Define the update form UI for each case.
