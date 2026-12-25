export type RowEditable = "priority" | "state" | "labels" | "assignee";

export type RowEdit = (property: RowEditable, anchor: HTMLElement) => void;
