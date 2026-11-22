// Quiz slides only make sense live: hide `liveOnly: true` slides outside `slidev dev`.
export default ({ mode }: { mode?: string }) => [
  {
    name: 'live-only-slides',
    async transformSlide(_content: string, frontmatter: Record<string, unknown>) {
      if (frontmatter.liveOnly && mode !== 'dev') frontmatter.hide = true
      return undefined
    },
  },
]
