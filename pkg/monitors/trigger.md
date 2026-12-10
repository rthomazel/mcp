# Types

## Trigger

1. monitors map[string]Monitor
2. names []string
3. loader \*Loader[Config]
4. renderers map[string]map[string]notify.Renderer, the renderer of each notifying event type by format, nil when the server gives none

Runs a monitor on demand: the monitor list and the loader of the monitors file the scheduled tasks use.

## TriggerOption

A function that sets an optional part of a Trigger.

# Functions

## NewTrigger(list []Monitor, loader \*Loader[Config], options ...TriggerOption) \*Trigger

Index the monitors by name, keep the names sorted and apply the options.

## WithRenderers(renderers map[string]map[string]notify.Renderer) TriggerOption

Give the trigger the renderers of the server, built as the notification source's are, so the text of an event is the one the delivery worker would produce.

## Trigger.Names() []string

The names, sorted.

## Trigger.Run(ctx Context, name string, given Params, dryRun bool) (RunResult, error)

1. Find the monitor by name.
2. Read the current monitors configuration and the monitor's entry.
3. Choose the settings and where they came from: given when it is not nil, else the entry's when there is one, else none, the monitor's defaults.
4. Ask the monitor to validate the settings.
5. If this is not a dry run and there is no entry or it is disabled, refuse.
6. Put a capture on the context for the mode and call the monitor's Run with the settings.
7. If the context is done, return its error.
8. Give each captured event its message with Trigger.render.
9. Return the monitor, the mode, the source of the settings, the captured events and the failure message of the run, empty when it succeeded.

#### Errors

- **1.** if the name is unknown, return ErrInvalidInput naming the monitors the server has.

---

- **2.** if the configuration cannot be read, return the wrapped error.

---

- **4.** if the settings are refused, return ErrInvalidInput wrapping the monitor's reason.

---

- **5.** return ErrInvalidInput saying the monitor is not enabled in the monitors file, so it can only be dry run.

---

- **6.** a failure of the monitor is not returned: it goes to the result, with the events listed until then.

Unlike the scheduler, a run on demand does not skip a monitor that is disabled or has no entry when it is dry run: the point is to see what it would do. The monitors must have been built with a CapturingEvents for the capture to divert anything.

## Trigger.render(ctx Context, event \*RunEvent)

1. Find the renderer of the event's type in the default format. If there is none, leave the event as it is.
2. Build an outbox event from the type, subject and data and call RenderPlainText on it.
3. Set Message to the text, or MessageFailure to the error's message.

The renderers read only the event's type, subject and data, so the outbox event has no id or times. Rendering is read-only and runs after the monitor, for a dry run and a real run alike, with the deadline of the call; a renderer that fails never fails the run.
