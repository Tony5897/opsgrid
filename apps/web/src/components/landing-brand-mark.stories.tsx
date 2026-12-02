import type { Meta, StoryObj } from "@storybook/react-vite";
import { LandingBrandMark } from "./landing-brand-mark";

const meta = {
  title: "Landing/Brand mark",
  component: LandingBrandMark,
  args: { revealing: false },
  decorators: [
    (Story) => (
      <div className="py-6">
        <Story />
      </div>
    ),
  ],
} satisfies Meta<typeof LandingBrandMark>;

export default meta;
type Story = StoryObj<typeof meta>;

export const StaticLight: Story = { globals: { theme: "light" } };
export const StaticDark: Story = { globals: { theme: "dark" } };
export const RevealLight: Story = { globals: { theme: "light" }, args: { revealing: true } };
export const RevealDark: Story = { globals: { theme: "dark" }, args: { revealing: true } };
