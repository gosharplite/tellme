Feature: Reading a local video with the agent

  # Interface truth (CLI end, `chat` module) — round 099 (ADR 0069; closes #212). The agent can read a
  # local video and show it to a provider that declares it can take video (`VIDEO: true`), on BOTH
  # families: the OpenAI-compatible wire carries it as an inline `video_url` data-URI part, the
  # Gemini/Vertex wire as an `inlineData` blob with the video's MIME type. The video's kind comes from its
  # CONTENT (an MP4 must hold a video track; a WebM must declare the `webm` document type AND a video
  # track — the round-099 PR-review decision R-2), never its name.
  # The `read_video` tool is offered ONLY when the selected provider declares `VIDEO: true` — independently
  # of `VISION`. A video past the selected family's inline ceiling, or a file that is not a supported video,
  # fails LOUDLY (the size refusal names the selected family's limit in MiB — decision R-3; the kind refusal
  # names what was found) and no video reaches the request. A provider that
  # declares `VIDEO: true` but rejects the video fails exactly as any provider failure does today.
  # Acceptance journey: specs/plans/099-read-video-tool/features/acceptance/reading-a-local-video-with-the-agent.feature.
  #
  # The model's request to read a file is scripted by the fake endpoint in the Given, so each Example's
  # single Act is the prompt run (the round-062 image precedent).

  Rule: The agent can show a local video to a model that can take videos

    Example: The model reads an MP4 clip and the request carries it
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "clip.mp4" in the MP4 format
      And a configured provider "screen" that can take videos and whose endpoint asks tellme to read the video "clip.mp4" and then answers with "a ball bouncing"
      When the operator starts tellme with the prompt "What happens in clip.mp4?"
      Then the request carried the video file "clip.mp4"
      And the video was attached as a "video/mp4" video
      And tellme prints the provider's answer "a ball bouncing"
      And tellme exits successfully

    Example: The model reads a WebM recording and the request carries it as WebM
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "talk.webm" in the WebM format
      And a configured provider "screen" that can take videos and whose endpoint asks tellme to read the video "talk.webm" and then answers with "a person speaking"
      When the operator starts tellme with the prompt "Summarise talk.webm"
      Then the request carried the video file "talk.webm"
      And the video was attached as a "video/webm" video
      And tellme exits successfully

    Example: The video's kind comes from its content, not its name
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "recording.bin" in the MP4 format
      And a configured provider "screen" that can take videos and whose endpoint asks tellme to read the video "recording.bin" and then answers with "a street at night"
      When the operator starts tellme with the prompt "What is in recording.bin?"
      Then the request carried the video file "recording.bin"
      And the video was attached as a "video/mp4" video
      And tellme exits successfully

  Rule: A Gemini model that can take videos is shown a local video

    Example: The model reads an MP4 clip and the Vertex request carries it
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "clip.mp4" in the MP4 format
      And a configured Gemini provider "lens" that can take videos and whose endpoint asks tellme to read the video "clip.mp4" and then answers with "a ball bouncing"
      When the operator starts tellme with the prompt "What happens in clip.mp4?"
      Then the request carried the video file "clip.mp4"
      And the video was attached as a "video/mp4" video
      And tellme prints the provider's answer "a ball bouncing"
      And tellme exits successfully

    Example: The model reads a WebM recording and the Vertex request carries it as WebM
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "talk.webm" in the WebM format
      And a configured Gemini provider "lens" that can take videos and whose endpoint asks tellme to read the video "talk.webm" and then answers with "a person speaking"
      When the operator starts tellme with the prompt "Summarise talk.webm"
      Then the request carried the video file "talk.webm"
      And the video was attached as a "video/webm" video
      And tellme exits successfully

  Rule: The read-video tool is offered only when the selected model is declared to take videos

    Example: A model declared for neither pictures nor videos is offered no read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "plain" that can take neither images nor videos whose endpoint reports the offered tools and then answers with "text only"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered no read-video tool
      And tellme exits successfully

    Example: A model declared for videos is offered the read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "screen" that can take videos whose endpoint reports the offered tools and then answers with "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered the read-video tool
      And tellme exits successfully

    Example: A Gemini model declared for videos is offered the read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured Gemini provider "lens" that can take videos whose endpoint answers with "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered the read-video tool
      And tellme exits successfully

    Example: A Gemini model not declared for videos is offered no read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured Gemini provider "plain" that cannot take videos whose endpoint answers with "text only"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered no read-video tool
      And tellme exits successfully

  Rule: Taking videos and taking pictures are declared independently

    Example: A model declared for videos only is not offered the read-image tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "screen" that can take videos whose endpoint reports the offered tools and then answers with "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered no read-image tool
      And tellme exits successfully

    Example: A model declared for pictures only is not offered the read-video tool
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "eye" that can take images whose endpoint reports the offered tools and then answers with "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered no read-video tool
      And tellme exits successfully

    Example: A model declared for both is offered both tools
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "both" that can take images and videos whose endpoint reports the offered tools and then answers with "ready"
      When the operator starts tellme with the prompt "What tools can you use?"
      Then the request offered the read-video tool
      And the request offered the read-image tool
      And tellme exits successfully

  Rule: A video past the selected family's size limit is refused before it is sent, naming that limit

    Example: A video past every limit is refused on the OpenAI-compatible family
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "long.mp4" larger than every video size limit
      And a configured provider "screen" that can take videos and whose endpoint asks tellme to read the video "long.mp4" and then answers with "ok"
      When the operator starts tellme with the prompt "What happens in long.mp4?"
      Then the tool result reported the video is too large for the 32 MiB limit
      And the request carried no video
      And tellme exits successfully

    Example: A video within the OpenAI-compatible limit but past the Gemini limit is refused on Gemini
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "medium.mp4" larger than the Gemini video size limit but within the other limit
      And a configured Gemini provider "lens" that can take videos and whose endpoint asks tellme to read the video "medium.mp4" and then answers with "ok"
      When the operator starts tellme with the prompt "What happens in medium.mp4?"
      Then the tool result reported the video is too large for the 14 MiB limit
      And the request carried no video
      And tellme exits successfully

  Rule: A file that is not a supported video is refused, naming what was found

    Scenario Outline: A <content> file is refused, whatever it is called
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a file "<file>" whose content is "<content>"
      And a configured provider "screen" that can take videos and whose endpoint asks tellme to read the video "<file>" and then answers with "ok"
      When the operator starts tellme with the prompt "What is in <file>?"
      Then the tool result reported the content is not a supported video
      And the refusal named what it found as "<found>"
      And the request carried no video
      And tellme exits successfully

      Examples:
        | file       | content                        | found                                  |
        | shot.mp4   | a PNG picture                  | a picture                              |
        | notes.webm | plain text                     | unknown content                        |
        | movie.webm | a Matroska video               | a Matroska video                       |
        | old.mp4    | an AVI video                   | an AVI video                           |
        | photo.mp4  | a HEIC picture                 | an MP4-family file with no video track |
        | song.mp4   | sound only, in the MP4 family  | an MP4-family file with no video track |
        | voice.webm | sound only, in the WebM format | a WebM file with no video track        |

    Example: A Gemini model is spared a file that is not a video, too
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a file "movie.webm" whose content is "a Matroska video"
      And a configured Gemini provider "lens" that can take videos and whose endpoint asks tellme to read the video "movie.webm" and then answers with "ok"
      When the operator starts tellme with the prompt "What is in movie.webm?"
      Then the tool result reported the content is not a supported video
      And the refusal named what it found as "a Matroska video"
      And the request carried no video
      And tellme exits successfully

  Rule: A picture and a video read in one step are shown together, in call order, after the results

    Example: The model reads a picture and then a video in one step
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds an image file "frame.png" that is a PNG picture
      And the workspace holds a video file "clip.mp4" in the MP4 format
      And a configured provider "both" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "frame.png" and then the video "clip.mp4" and then answers with "the frame is from the clip"
      When the operator starts tellme with the prompt "Is frame.png taken from clip.mp4?"
      Then the step showed the picture "frame.png" and then the video "clip.mp4" together after the results
      And tellme prints the provider's answer "the frame is from the clip"
      And tellme exits successfully

    Example: A Gemini model reads a picture and then a video in one step
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds an image file "frame.png" that is a PNG picture
      And the workspace holds a video file "clip.mp4" in the MP4 format
      And a configured Gemini provider "lens" that can take images and videos and whose endpoint asks tellme, in one step, to read the image "frame.png" and then the video "clip.mp4" and then answers with "the frame is from the clip"
      When the operator starts tellme with the prompt "Is frame.png taken from clip.mp4?"
      Then the step showed the picture "frame.png" and then the video "clip.mp4" together after the results
      And tellme exits successfully

  Rule: A turn that reads no video is untouched

    Example: A model that can take videos answers a plain prompt
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And a configured provider "screen" that can take videos whose endpoint reports the offered tools and then answers with "plain answer"
      When the operator starts tellme with the prompt "Say hello"
      Then the request carried no video
      And tellme prints the provider's answer "plain answer"
      And tellme exits successfully

  Rule: A model wrongly declared to take videos fails as any provider failure does

    Example: The endpoint rejects the request that carries the video
      Given the operator has a runnable tellme installation
      And the runtime home is "ait-tmg"
      And the workspace holds a video file "clip.mp4" in the MP4 format
      And a configured provider "screen" that can take videos and whose endpoint asks tellme to read the video "clip.mp4" and then rejects the request that carries it
      When the operator starts tellme with the prompt "What happens in clip.mp4?"
      Then the request carried the video file "clip.mp4"
      And tellme refuses to proceed
      And tellme explains on stderr that "the provider request failed"
      And tellme exits with the provider error code
      And tellme says nothing about the video setting

  # Not expressed here, by design — carried by [WITNESS] unit pins scheduled by /axb-tasks (spec
  # FR-012, NFR-001, NFR-002, NFR-004, EC-001, EC-004, EC-006): the payload estimate counts a video by its
  # size exactly as a picture (clarify Q1); text-only and picture-only requests stay byte-identical on both
  # families; a video is never stored in the session history; each family's limit is inclusive at the
  # boundary; an empty or unreadable file is refused; a reason-less `read_video` call never executes; a stale
  # request for the tool after the provider stopped declaring video takes the existing unknown-tool path; a
  # legacy QuickTime file without a leading `ftyp` is refused as unknown content; a file both too large and not
  # a video gets the size refusal; reverting the `video_url` part to `image_url` reds a pin (spec EC-005,
  # EC-009, EC-010 added by the PR #213 review). The Gemini video bound was resolved by technical research:
  # the 14 MiB part fits every documented bound (ADR 0069, live spec 2026-12-07).
