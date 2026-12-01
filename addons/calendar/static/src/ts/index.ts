const dialogs = document.querySelectorAll<HTMLDialogElement>("dialog[data-calendar-dialog]");
const uiLocale = document.documentElement.lang === "es" ? "es-PE" : "en-US";
const browserTimeZone = Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";
const displayTimeZoneKey = "goep.calendar.display-time-zone";
const calendarURL = new URL(window.location.href);
let savedDisplayTimeZone = "";
try {
  savedDisplayTimeZone = localStorage.getItem(displayTimeZoneKey) ?? "";
  if (savedDisplayTimeZone) new Intl.DateTimeFormat(uiLocale, { timeZone: savedDisplayTimeZone });
} catch {
  savedDisplayTimeZone = "";
}
const calendarTimeZone = savedDisplayTimeZone || calendarURL.searchParams.get("tz") || browserTimeZone;
const timeZoneOption = (timeZone: string) => {
  if (timeZone === "UTC") return new Option("UTC", timeZone);
  const city = timeZone.split("/").pop()?.replace(/_/g, " ") || timeZone;
  const zoneName = new Intl.DateTimeFormat(uiLocale, {
    timeZone,
    timeZoneName: "long",
  }).formatToParts(new Date()).find((part) => part.type === "timeZoneName")?.value;
  return new Option(zoneName ? city + " (" + zoneName + ")" : city, timeZone);
};
if (calendarURL.searchParams.get("tz") !== calendarTimeZone) {
  calendarURL.searchParams.set("tz", calendarTimeZone);
  window.location.replace(calendarURL.toString());
}

const supportedTimeZones = typeof Intl.supportedValuesOf === "function"
  ? Intl.supportedValuesOf("timeZone")
  : [];
const allTimeZones = [...new Set(["UTC", ...supportedTimeZones, browserTimeZone, calendarTimeZone])].sort();
const displayTimeZoneSelect = document.querySelector<HTMLSelectElement>("[data-calendar-display-timezone]");
if (displayTimeZoneSelect) {
  displayTimeZoneSelect.replaceChildren(...allTimeZones.map(timeZoneOption));
  displayTimeZoneSelect.value = calendarTimeZone;
  displayTimeZoneSelect.addEventListener("change", () => {
    const url = new URL(window.location.href);
    url.searchParams.set("tz", displayTimeZoneSelect.value);
    try {
      localStorage.setItem(displayTimeZoneKey, displayTimeZoneSelect.value);
    } catch {
      // The URL still preserves the selected display zone if storage is unavailable.
    }
    window.location.assign(url.toString());
  });
}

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

const accessForm = document.querySelector<HTMLFormElement>("form[data-calendar-access-form]");
const accessRoleList = accessForm?.querySelector<HTMLElement>("[data-access-role-list]");
if (accessForm && accessRoleList) {
  const updateAccessRoleVisibility = () => {
    const rolesOnly = accessForm.querySelector<HTMLInputElement>('input[name="visibility"]:checked')?.value === "roles";
    accessRoleList.hidden = !rolesOnly;
    accessRoleList.querySelectorAll<HTMLInputElement>('input[name="role_ids"]').forEach((checkbox) => {
      checkbox.disabled = !rolesOnly;
    });
  };

  accessForm.querySelectorAll<HTMLInputElement>('input[name="visibility"]').forEach((radio) => {
    radio.addEventListener("change", updateAccessRoleVisibility);
  });
  updateAccessRoleVisibility();
}

const form = document.querySelector<HTMLFormElement>("form[data-event-form]");
if (form) {
  const frequencySelect = form.querySelector<HTMLSelectElement>("select[data-frequency]");
  const recurrenceSection = form.querySelector<HTMLElement>("[data-recurrence-section]");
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
    setSection(recurrenceSection, repeating);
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
    const isAllDay = Boolean(allDay?.checked);
    form.querySelectorAll<HTMLElement>("[data-time-fields]").forEach((section) => {
      section.classList.toggle("calendar-date-time-all-day", isAllDay);
    });
    form.querySelectorAll<HTMLInputElement>("[data-time-input]").forEach((input) => {
      input.hidden = isAllDay;
    });
    if (startTime) startTime.required = !isAllDay;
    if (endTime) endTime.required = !isAllDay;
  };
  allDay?.addEventListener("change", () => {
    if (allDay.checked && startDate && endDate) endDate.value = startDate.value;
    updateAllDayFields();
    validateDateRange();
  });

  startDate?.addEventListener("change", () => {
    if (allDay?.checked && endDate) endDate.value = startDate.value;
    validateDateRange();
  });

  const validateDateRange = () => {
    if (!startDate || !endDate) return;
    endDate.min = startDate.value;
    const startValue = `${startDate.value}T${allDay?.checked ? "00:00" : startTime?.value ?? "00:00"}`;
    const endValue = `${endDate.value}T${allDay?.checked ? "23:59" : endTime?.value ?? "00:00"}`;
    endDate.setCustomValidity(endValue <= startValue ? form.dataset.dateRangeError ?? "" : "");
  };
  [startDate, endDate, startTime, endTime].forEach((input) => input?.addEventListener("input", validateDateRange));
  allDay?.addEventListener("change", validateDateRange);

  const timeZoneSelect = form.querySelector<HTMLSelectElement>("[data-event-timezone]");
  const timeZoneConversionError = form.querySelector<HTMLElement>("[data-timezone-conversion-error]");
  const timeZoneConversionMessage = form.querySelector<HTMLElement>("[data-timezone-conversion-message]");
  const keepOriginalTimeZone = form.querySelector<HTMLButtonElement>("[data-timezone-keep-original]");
  keepOriginalTimeZone?.addEventListener("click", () => {
    timeZoneSelect?.setCustomValidity("");
    if (timeZoneConversionError) timeZoneConversionError.hidden = true;
  });
  allDay?.addEventListener("change", () => {
    if (!allDay.checked) return;
    timeZoneSelect?.setCustomValidity("");
    if (timeZoneConversionError) timeZoneConversionError.hidden = true;
  });
  if (timeZoneSelect) {
    const savedTimeZone = timeZoneSelect.value;
    const timeZones = [...new Set([...allTimeZones, savedTimeZone].filter(Boolean))].sort();
    timeZoneSelect.replaceChildren(...timeZones.map(timeZoneOption));
    timeZoneSelect.value = savedTimeZone || browserTimeZone;

    let previousTimeZone = timeZoneSelect.value;
    const existingEvent = Boolean(form.querySelector<HTMLInputElement>('input[name="id"]'));
    if (existingEvent) {
      const dateTimeFormatter = (timeZone: string) => new Intl.DateTimeFormat("en-US", {
        timeZone,
        calendar: "gregory",
        numberingSystem: "latn",
        year: "numeric",
        month: "2-digit",
        day: "2-digit",
        hour: "2-digit",
        minute: "2-digit",
        hourCycle: "h23",
      });
      const partsInZone = (instant: number, timeZone: string) => {
        const parts = Object.fromEntries(dateTimeFormatter(timeZone).formatToParts(new Date(instant)).map(({ type, value }) => [type, value]));
        return {
          year: Number(parts.year),
          month: Number(parts.month),
          day: Number(parts.day),
          hour: Number(parts.hour),
          minute: Number(parts.minute),
        };
      };
      const partsMatch = (left: ReturnType<typeof partsInZone>, right: ReturnType<typeof partsInZone>) =>
        left.year === right.year && left.month === right.month && left.day === right.day && left.hour === right.hour && left.minute === right.minute;
      const localTimeToInstant = (date: string, time: string, timeZone: string) => {
        const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);
        const timeMatch = /^(\d{2}):(\d{2})$/.exec(time);
        if (!match || !timeMatch) return null;
        const localParts = {
          year: Number(match[1]), month: Number(match[2]), day: Number(match[3]),
          hour: Number(timeMatch[1]), minute: Number(timeMatch[2]),
        };
        const localAsUTC = Date.UTC(localParts.year, localParts.month - 1, localParts.day, localParts.hour, localParts.minute);
        const offsets = new Set<number>();
        for (let hours = -36; hours <= 36; hours += 6) {
          const sample = localAsUTC + hours * 60 * 60 * 1000;
          const sampleParts = partsInZone(sample, timeZone);
          const representedAsUTC = Date.UTC(sampleParts.year, sampleParts.month - 1, sampleParts.day, sampleParts.hour, sampleParts.minute);
          offsets.add(representedAsUTC - sample);
        }
        const matches = [...offsets]
          .map((offset) => localAsUTC - offset)
          .filter((instant) => partsMatch(partsInZone(instant, timeZone), localParts));
        return matches.length === 1 ? matches[0] : null;
      };
      const localFieldsAt = (instant: number, timeZone: string) => {
        const parts = partsInZone(instant, timeZone);
        const pad = (value: number) => String(value).padStart(2, "0");
        return {
          date: `${parts.year}-${pad(parts.month)}-${pad(parts.day)}`,
          time: `${pad(parts.hour)}:${pad(parts.minute)}`,
        };
      };

      timeZoneSelect.addEventListener("change", () => {
        const nextTimeZone = timeZoneSelect.value;
        if (nextTimeZone === previousTimeZone || allDay?.checked) {
          previousTimeZone = nextTimeZone;
          return;
        }
        if (!startDate || !endDate || !startTime || !endTime) return;
        const startInstant = localTimeToInstant(startDate.value, startTime.value, previousTimeZone);
        const endInstant = localTimeToInstant(endDate.value, endTime.value, previousTimeZone);
        if (startInstant === null || endInstant === null) {
          timeZoneSelect.value = previousTimeZone;
          timeZoneSelect.setCustomValidity(timeZoneSelect.dataset.timezoneInvalidMessage ?? "");
          if (timeZoneConversionError) {
            timeZoneConversionError.hidden = false;
          }
          if (timeZoneConversionMessage) {
            timeZoneConversionMessage.textContent = timeZoneConversionError?.dataset.timezoneConversionMessageText ?? "";
          }
          return;
        }
        const convertedStart = localFieldsAt(startInstant, nextTimeZone);
        const convertedEnd = localFieldsAt(endInstant, nextTimeZone);
        startDate.value = convertedStart.date;
        startTime.value = convertedStart.time;
        endDate.value = convertedEnd.date;
        endTime.value = convertedEnd.time;
        previousTimeZone = nextTimeZone;
        timeZoneSelect.setCustomValidity("");
        if (timeZoneConversionError) timeZoneConversionError.hidden = true;
        validateDateRange();
      });
    }
  }

  form.addEventListener("submit", (event) => {
    const ordinal = form.querySelector<HTMLSelectElement>("#repeat-position")?.value ?? "0";
    const monthlyOrdinal = selectedUnit() === "monthly" && ordinal !== "0";
    const weekdayBoxes = [...form.querySelectorAll<HTMLInputElement>("[data-month-weekdays] input[name=weekdays]")];
    if (monthlyOrdinal && weekdayBoxes.filter((input) => input.checked).length !== 1) {
      event.preventDefault();
      const first = weekdayBoxes[0];
      if (first) {
        first.setCustomValidity(form.dataset.ordinalWeekdayError ?? "");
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
    if (!window.confirm(deleteForm.dataset.confirmMessage ?? "")) event.preventDefault();
  });
}

for (const form of document.querySelectorAll<HTMLFormElement>("form[data-loading-form]")) {
  form.addEventListener("submit", (event) => {
    if (event.defaultPrevented) return;
    if (form.dataset.submitting === "true") {
      event.preventDefault();
      return;
    }

    form.dataset.submitting = "true";
    form.setAttribute("aria-busy", "true");
    form.querySelectorAll<HTMLButtonElement>("button[data-loading-submit]").forEach((button) => {
      button.disabled = true;
      const idle = button.querySelector<HTMLElement>("[data-submit-idle]");
      const loading = button.querySelector<HTMLElement>("[data-submit-loading]");
      if (idle) idle.hidden = true;
      if (loading) loading.hidden = false;
    });
    form.querySelectorAll<HTMLButtonElement>("button[data-dialog-close]").forEach((button) => {
      button.disabled = true;
    });
  });
}
