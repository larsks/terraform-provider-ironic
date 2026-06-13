# Fix for Inconsistent State Issue with `driver_info` in ironic_node Resource

## Problem Description

The issue was that the `ironic_node` resource was producing "inconsistent values for sensitive attribute" errors for the `driver_info` field during apply operations. This occurred when:

1. The `driver_info` field (marked as sensitive) contained unknown values during plan generation
2. The `UseStateForUnknown()` plan modifier told Terraform to use the current state value when the plan value was unknown
3. During apply, the `readNodeData` function would unconditionally overwrite the `driver_info` with the API response
4. If the API returned a different representation of the sensitive data (due to internal processing), this caused Terraform to detect an inconsistency

## Root Cause

The problem was in the `readNodeData` function where sensitive attributes were being unconditionally overwritten with API responses during the Update operation. This violated the contract of the `UseStateForUnknown()` plan modifier, which expects consistent values between plan and apply phases.

## Solution

The fix implements a selective preservation strategy for sensitive attributes during updates:

### 1. New Function: `readNodeDataWithSensitivePreservation`

Added a new function that accepts a `preserveSensitive` flag to control whether sensitive attributes should be preserved:

```go
func (r *NodeResource) readNodeDataWithSensitivePreservation(
    ctx context.Context,
    model *NodeResourceModel,
    diagnostics *diag.Diagnostics,
    preserveSensitive bool,
)
```

### 2. Conditional Preservation Logic

For `driver_info` and `instance_info` (both sensitive attributes), the logic now:

- **During Updates (`preserveSensitive=true`)**: Preserves the existing model values when they are not null/unknown
- **During Reads/Creates (`preserveSensitive=false`)**: Uses the API response values normally

### 3. Updated Update Method

The `Update` method now calls `readNodeDataWithSensitivePreservation(ctx, &plan, &resp.Diagnostics, true)` instead of the regular `readNodeData` function.

## Code Changes

### Modified Files:
- `/ironic/node_resource.go`: Updated `readNodeData` logic and added preservation functionality
- `/ironic/node_resource_test.go`: Added comprehensive tests for the fix

### Key Changes:

1. **Added sensitive attribute preservation in `readNodeData`**:
   ```go
   // For sensitive attributes during updates, preserve planned values to avoid inconsistent state errors
   if preserveSensitive && !preservedDriverInfo.IsNull() && !preservedDriverInfo.IsUnknown() {
       model.DriverInfo = preservedDriverInfo
   } else {
       model.DriverInfo = driverInfo
   }
   ```

2. **Updated Update method to use preservation**:
   ```go
   // Read the updated node with sensitive attribute preservation
   r.readNodeDataWithSensitivePreservation(ctx, &plan, &resp.Diagnostics, true)
   ```

## Benefits

1. **Prevents Inconsistent State Errors**: Sensitive attributes maintain consistency between plan and apply phases
2. **Preserves Security**: Sensitive values are not unnecessarily overwritten with potentially different API representations
3. **Maintains Functionality**: Normal read and create operations work unchanged
4. **Framework Compliant**: Properly supports the `UseStateForUnknown()` plan modifier behavior

## Testing

Added comprehensive tests that verify:
- Sensitive attributes are preserved during updates when they have values
- Normal read operations still update from API responses
- Null and unknown values are handled correctly
- The preservation logic works for both `driver_info` and `instance_info`

## Impact

This fix resolves the "Provider produced inconsistent result after apply" errors that users were experiencing when:
- Node state changes were triggered by action attributes (`available`, `manage`, etc.)
- The `driver_info` contained unknown values during planning
- Terraform detected inconsistencies between planned and actual values

The fix is backward compatible and doesn't change the external API behavior of the provider.