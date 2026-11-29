const dialogs = document.querySelectorAll<HTMLDialogElement>("dialog[data-calendar-dialog]");
const browserTimeZone = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
const calendarURL = new URL(window.location.href);
if (!calendarURL.searchParams.has("tz")) {
  calendarURL.searchParams.set("tz", browserTimeZone);
  window.location.replace(calendarURL.toString());
}

document.querySelectorAll<HTMLInputElement>("[data-calendar-timezone]").forEach((input) => {
  input.value = browserTimeZone;
});

const calendarSwitchForm = document.querySelector<HTMLFormElement>("form[data-calendar-switch-form]");
const calendarSelect = calendarSwitchForm?.querySelector<HTMLSelectElement>("select[name=calendar]");
calendarSelect?.addEventListener("change", () => calendarSwitchForm?.requestSubmit());

for (const dialog of dialogs) {
  if (!dialog.open) dialog.showModal();
  dialog.addEventListener("close", () => {
    const url = new URL(window.location.href);
    if (url.searchParams.has("dialog")) {
      url.searchParams.delete("dialog");
      url.searchParams.delete("event");
      window.history.replaceState(null, "", url.toString());
    }
  });
}

for (const button of document.querySelectorAll<HTMLButtonElement>("[data-dialog-close]")) {
  button.addEventListener("click", () => button.closest("dialog")?.close());
}

const form = document.querySelector<HTMLFormElement>("form[data-event-form]");
if (form) {
  const frequencySelect = form.querySelector<HTMLSelectElement>("select[data-frequency]");
  const repeatOptions = form.querySelector<HTMLElement>("[data-repeat-options]");
  const unitSelect = form.querySelector<HTMLSelectElement>("[data-repeat-unit]");
  const customUnit = form.querySelector<HTMLElement>("[data-custom-unit]");
  const unitLabel = form.querySelector<HTMLElement>("[data-unit-label]");
  const weeklyDays = form.querySelector<HTMLElement>("[data-weekdays]");
  const monthPattern = form.querySelector<HTMLElement>("[data-month-pattern]");
  const monthDays = form.querySelector<HTMLElement>("[data-month-weekdays]");
  const ending = form.querySelector<HTMLElement>("[data-repeat-ending]");
  const untilDate = form.querySelector<HTMLElement>("[data-repeat-until]");
  const countField = form.querySelector<HTMLElement>("[data-repeat-count]");
  const allDay = form.querySelector<HTMLInputElement>("#event-all-day");
  const untilInput = form.querySelector<HTMLInputElement>("#repeat-until-date");
  const countInput = form.querySelector<HTMLInputElement>("#repeat-count-value");
  const startDate = form.querySelector<HTMLInputElement>("#event-start-date");
  const endDate = form.querySelector<HTMLInputElement>("#event-end-date");
  const startTime = form.querySelector<HTMLInputElement>("#event-start-time");
  const endTime = form.querySelector<HTMLInputElement>("#event-end-time");

  const setSection = (section: HTMLElement | null, visible: boolean) => {
    if (!section) return;
    section.hidden = !visible;
    section.querySelectorAll<HTMLInputElement | HTMLSelectElement>("input, select").forEach((control) => {
      control.disabled = !visible;
    });
  };

  const selectedFrequency = () => frequencySelect?.value ?? "none";
  const selectedUnit = () => selectedFrequency() === "custom" ? unitSelect?.value ?? "daily" : selectedFrequency();

  const updateRecurrenceFields = () => {
    const frequency = selectedFrequency();
    const unit = selectedUnit();
    const repeating = frequency !== "none";
    setSection(repeatOptions, repeating);
    setSection(customUnit, repeating && frequency === "custom");
    if (unitLabel) unitLabel.hidden = frequency === "custom";
    setSection(weeklyDays, repeating && unit === "weekly");
    setSection(monthPattern, repeating && unit === "monthly");
    const position = form.querySelector<HTMLSelectElement>("#repeat-position")?.value ?? "0";
    setSection(monthDays, repeating && unit === "monthly" && position !== "0");
    const endType = form.querySelector<HTMLSelectElement>("#repeat-end-type")?.value ?? "never";
    setSection(ending, repeating);
    setSection(untilDate, repeating && endType === "until");
    setSection(countField, repeating && endType === "count");
    if (untilInput) untilInput.required = repeating && endType === "until";
    if (countInput) countInput.required = repeating && endType === "count";
  };

  frequencySelect?.addEventListener("change", updateRecurrenceFields);
  unitSelect?.addEventListener("change", updateRecurrenceFields);
  form.querySelector<HTMLSelectElement>("#repeat-position")?.addEventListener("change", updateRecurrenceFields);
  form.querySelector<HTMLSelectElement>("#repeat-end-type")?.addEventListener("change", updateRecurrenceFields);

  const updateAllDayFields = () => {
    form.querySelectorAll<HTMLElement>("[data-time-fields]").forEach((section) => {
      section.hidden = Boolean(allDay?.checked);
    });
    if (startTime) startTime.required = !allDay?.checked;
    if (endTime) endTime.required = !allDay?.checked;
  };
  allDay?.addEventListener("change", updateAllDayFields);

  const validateDateRange = () => {
    if (!startDate || !endDate) return;
    endDate.min = startDate.value;
    const startValue = `${startDate.value}T${allDay?.checked ? "00:00" : startTime?.value ?? "00:00"}`;
    const endValue = `${endDate.value}T${allDay?.checked ? "23:59" : endTime?.value ?? "00:00"}`;
    endDate.setCustomValidity(endValue <= startValue ? "La fecha y hora final debe ser posterior al inicio." : "");
  };
  [startDate, endDate, startTime, endTime].forEach((input) => input?.addEventListener("input", validateDateRange));
  allDay?.addEventListener("change", validateDateRange);

  const timeZone = form.querySelector<HTMLInputElement>("[data-timezone]");
  if (timeZone && !timeZone.value) {
    timeZone.value = browserTimeZone;
  }

  form.addEventListener("submit", (event) => {
    const ordinal = form.querySelector<HTMLSelectElement>("#repeat-position")?.value ?? "0";
    const monthlyOrdinal = selectedUnit() === "monthly" && ordinal !== "0";
    const weekdayBoxes = [...form.querySelectorAll<HTMLInputElement>("[data-month-weekdays] input[name=weekdays]")];
    if (monthlyOrdinal && weekdayBoxes.filter((input) => input.checked).length !== 1) {
      event.preventDefault();
      const first = weekdayBoxes[0];
      if (first) {
        first.setCustomValidity("Selecciona un único día de la semana para el ordinal mensual.");
        first.reportValidity();
        first.addEventListener("change", () => first.setCustomValidity(""), { once: true });
      }
    }
  });

  updateRecurrenceFields();
  updateAllDayFields();
  validateDateRange();
}

for (const deleteForm of document.querySelectorAll<HTMLFormElement>("form[data-delete-event]")) {
  deleteForm.addEventListener("submit", (event) => {
    if (!window.confirm("¿Eliminar este evento y todas sus repeticiones?")) event.preventDefault();
  });
}
