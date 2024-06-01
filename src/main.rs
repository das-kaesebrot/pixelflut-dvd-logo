use std::fs;
use std::io::{prelude::*, Error};
use std::net::TcpStream;
use std::time::{Duration, Instant};

use args::args::PixelflutClientArgs;
use clap::Parser;
use image::{DynamicImage, RgbaImage};
use rand::Rng;
use simple_logger::SimpleLogger;

mod args;
mod image_util;
mod drawer;

#[tokio::main]
async fn main() -> std::io::Result<()> {
    SimpleLogger::new().env().init().unwrap();

    let args = PixelflutClientArgs::parse();

    let mut drift_x: i16 = args.drift_x as i16;
    let mut drift_y: i16 = args.drift_y as i16;

    let pixelflut_host = args.host;
    let pixelflut_port = args.port;

    let draw_duration = Duration::from_secs_f64(1 as f64 / args.draw_rate as f64);

    let mut info_counter = 0;

    let mut streams: Vec<TcpStream> = Vec::new();

    let mut image_path = args.image_path;
    if image_path.is_empty() {
        image_path = "assets/image.png".to_owned();
    }

    let im: DynamicImage = image_util::get_image_data(image_path.clone()).unwrap();

    log::info!("Connecting to '{pixelflut_host}:{pixelflut_port}'");
    log::info!("Using image from path '{image_path}'");

    // Connect to Pixelflut server
    let mut query_stream =
        TcpStream::connect((pixelflut_host.clone(), pixelflut_port.clone())).unwrap();
    query_stream
        .set_read_timeout(Some(Duration::from_secs(10)))
        .unwrap();
    query_stream
        .set_write_timeout(Some(Duration::from_secs(10)))
        .unwrap();

    log::info!("Successfully connected to server! Getting canvas size.");

    query_stream.write_all(b"SIZE\n")?;
    let mut size_buf: [u8; 1024] = [0; 1024];
    let result = query_stream.read(&mut size_buf)?;

    let size_str_result = std::str::from_utf8(&size_buf);

    query_stream.shutdown(std::net::Shutdown::Both)?;

    log::info!(
        "Read data '{}' ({result} byte)",
        size_str_result.unwrap_or("Empty").trim()
    );

    let size_str = size_str_result.unwrap();

    let size_split: Vec<&str> = size_str.trim().split(char::is_whitespace).collect();

    let canvas_width: i16 = size_split.get(1).unwrap().parse::<i16>().unwrap();
    let canvas_height: i16 = size_split.get(2).unwrap().parse::<i16>().unwrap();

    log::info!("Set canvas to [{canvas_width}, {canvas_height}]");

    let size;

    if args.conns.is_some() {
        size = args.conns.unwrap();
    } else {
        size = args.resize as u32;
    }

    let im_resized = im.resize(
        args.resize as u32,
        args.resize as u32,
        image::imageops::FilterType::Gaussian,
    );
    let mut im_rgb = im_resized.to_rgba8();

    // start offset
    let mut offset_x: i16 = rand::thread_rng().gen_range(0..(canvas_width - im_rgb.width() as i16));
    let mut offset_y: i16 =
        rand::thread_rng().gen_range(0..(canvas_height - im_rgb.height() as i16));

    log::info!("Start offset [{offset_x}, {offset_y}]");

    let mut failed_conns = 0;
    let max_failed_conns = 5;

    while streams.len() < size as usize {
        let result = create_stream(pixelflut_host.clone(), pixelflut_port);

        if result.is_err() {
            failed_conns += 1;

            log::error!(
                "Couldn't open connection {} - Failed connections {}/{}",
                streams.len(),
                failed_conns,
                max_failed_conns
            );

            if failed_conns >= max_failed_conns {
                break;
            }

            continue;
        }

        streams.push(result.unwrap());
    }

    log::info!("Opened {} server connections", streams.len());

    image_util::change_color(&mut im_rgb);
    image_util::add_stroke(&mut im_rgb, args.stroke);

    let mut bounce = false;
    let mut field_to_draw = 1;
    let fields = args.fields as i16;

    // Draw the image on the Pixelflut canvas
    loop {
        let start = Instant::now();

        // Every 1000 iterations, display some stats
        if info_counter > 1000 {
            log::info!("Offset: [{offset_x}, {offset_y}] - Drift: [{drift_x}, {drift_y}]");
            info_counter = 0;
        }

        let bound_left = offset_x;
        let bound_right = offset_x + im_rgb.width() as i16;
        let bound_upper = offset_y;
        let bound_lower = offset_y + im_rgb.height() as i16;

        if bound_left <= 0 || bound_right > canvas_width as i16 {
            drift_x = -drift_x; // invert drift so that the image seems to bounce at the edge
            bounce = true;
        }

        if bound_upper <= 0 || bound_lower > canvas_height {
            drift_y = -drift_y;
            bounce = true;
        }

        if bounce {
            image_util::change_color(&mut im_rgb);
            image_util::add_stroke(&mut im_rgb, args.stroke);

            if args.jitter {
                drift_x = jitter_drift(&mut drift_x);
                drift_y = jitter_drift(&mut drift_y);
            }

            log::info!("Detected bounce");
            log::info!("Offset: [{offset_x}, {offset_y}] - Drift: [{drift_x}, {drift_y}]");
            bounce = false;
        }

        let mut duration = Duration::ZERO;
        while duration < draw_duration {
            draw_image(
                &mut streams,
                &im_rgb,
                (canvas_width, canvas_height),
                (offset_x, offset_y),
                field_to_draw,
                pixelflut_host.clone(),
                pixelflut_port,
            )?;

            field_to_draw += 1;
            if field_to_draw >= fields {
                field_to_draw = 1;
            }

            duration = start.elapsed();
        }

        offset_x += drift_x;
        offset_y += drift_y;

        info_counter += 1;

        if duration > Duration::from_secs(1) {
            log::warn!("Slow drawing ({:.2}s)", duration.as_secs_f32());
        }
    }
}

fn jitter_drift(drift: &mut i16) -> i16 {
    let drift_rng = rand::thread_rng().gen_range(0..9);

    if drift_rng == 0 {
        *drift += 1;
    }

    return *drift;
}

fn draw_image(
    stream: &mut Vec<TcpStream>,
    image: &RgbaImage,
    canvas_size: (i16, i16),
    offset: (i16, i16),
    field_to_draw: i16,
    host: String,
    port: u16,
) -> std::io::Result<()> {
    let mut conn_index = 0;

    for (pixel_x, pixel_y, rgb_values) in image.enumerate_pixels() {
        let x: i16 = pixel_x as i16 + offset.0;
        let y: i16 = pixel_y as i16 + offset.1;

        // starting to become transparent --> don't draw, skip pixel
        if rgb_values[3] <= 240 {
            log::debug!(
                "Skip [{x}, {y}] because of transparency [{}, {}, {}, {}]",
                rgb_values.0[0],
                rgb_values.0[1],
                rgb_values.0[2],
                rgb_values.0[3]
            );
            continue;
        }

        // only draw every n rows/columns
        if x % field_to_draw != 0 || y % field_to_draw != 0 {
            continue;
        }

        // skip if we're outside of canvas bounds
        if (x as i16) > canvas_size.0 as i16 {
            continue;
        }

        if (y as i16) > canvas_size.1 as i16 {
            continue;
        }

        if x < 0 || y < 0 {
            continue;
        }

        let command = format!(
            "PX {} {} {:02X}{:02X}{:02X}\n",
            x, y, rgb_values[0], rgb_values[1], rgb_values[2]
        );

        let result = stream[conn_index].write_all(command.as_bytes());

        if result.is_err() {
            log::warn!("Encountered an error while drawing pixel at [{x}, {y}], recreating stream");
            stream[conn_index] = create_stream(host.clone(), port).unwrap();
        }

        log::debug!("Conn index {conn_index}");

        if stream.len() > 1 {
            conn_index += 1;
            if conn_index > stream.len() - 1 {
                conn_index = 0;
            }
        }
    }

    Ok(())
}
