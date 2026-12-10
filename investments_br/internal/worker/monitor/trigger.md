# Types

## Trigger

Alias of monitors.Trigger, shared with the other servers; see its model in pkg/monitors.

# Functions

## NewTrigger(list []Monitor, loader \*Loader[Config], options ...TriggerOption) \*Trigger

Delegates to NewTrigger in pkg/monitors. TriggerOption is the alias of monitors.TriggerOption, and WithRenderers of monitors.WithRenderers.
